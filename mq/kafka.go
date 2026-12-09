package mq

import (
	"context"
	"errors"
	"github.com/Shopify/sarama"
	"github.com/YaooGo/common/config"
	log "github.com/sirupsen/logrus"
	"strings"
	"sync"
	"time"
)

var (
	kafkaProcuctClient = make(map[string]*KafkaProduct, 0)
	dbMutex            sync.RWMutex

	ErrKafkaPushTimeout         = errors.New("kafka async push timeout: buffer full or broker unavailable")
	ErrKafkaSendTimeout         = errors.New("kafka async send timeout")
	errKafkaAsyncProducerClosed = errors.New("kafka async producer is closed")
)

const (
	defaultAsyncPushTimeout = 5 * time.Second
	defaultAsyncSendTimeout = 30 * time.Second
)

type Settings struct {
	Host    string `json:"host"`
	Version string `json:"version"`
}

type KafkaProduct struct {
	brokers       []string
	version       string
	baseClient    sarama.Client
	asyncProducer sarama.AsyncProducer
	syncProcuder  sarama.SyncProducer
	asyncMu       sync.Mutex

	pushTimeout time.Duration
	sendTimeout time.Duration

	pushMu       sync.RWMutex
	pushProducer sarama.AsyncProducer
	pushDone     chan struct{}
	closeCh      chan struct{}
	pushWG       sync.WaitGroup
	closed       bool
}

func NewKafkaProduct(name ...string) (*KafkaProduct, error) {
	dbMutex.RLock()
	defer dbMutex.RUnlock()
	var tmpName string
	if len(name) == 0 {
		tmpName = "default"
	} else {
		tmpName = name[0]
	}
	productclient, ok := kafkaProcuctClient[tmpName]
	if !ok || productclient == nil {
		return nil, errors.New(" cannot be found " + tmpName + " kafka product client")
	}
	return productclient, nil
}

// 初始化生产者（保持向后兼容，配置缺失时 panic）
func KafkaProductSetup() {
	if err := KafkaProductSetupWithError(); err != nil {
		log.Panic(err.Error())
	}
}

// KafkaProductSetupWithError 初始化生产者并返回错误，避免直接 panic 导致进程退出
func KafkaProductSetupWithError() error {
	var mapredisSetting = make(map[string]Settings, 0)
	if err := config.Load("kafka", &mapredisSetting); err != nil {
		return errors.New("kafka load config failed: " + err.Error())
	}
	if _, ok := mapredisSetting["default"]; !ok {
		return errors.New("kafka config default is empty!")
	}
	for k, v := range mapredisSetting {
		client := initializeKafkaClient(v.Host, v.Version)
		dbMutex.Lock()
		oldClient := kafkaProcuctClient[k]
		kafkaProcuctClient[k] = client
		dbMutex.Unlock()
		if oldClient != nil {
			_ = oldClient.Close()
		}
		log.Infof("Init kafka key:%s addr:%s", k, v.Host)
	}
	return nil
}

// CloseAllKafka 优雅关闭并刷出所有已初始化的 Kafka 生产者
func CloseAllKafka() error {
	dbMutex.Lock()
	clients := make([]*KafkaProduct, 0, len(kafkaProcuctClient))
	for k, c := range kafkaProcuctClient {
		if c != nil {
			clients = append(clients, c)
		}
		delete(kafkaProcuctClient, k)
	}
	dbMutex.Unlock()

	var firstErr error
	for _, c := range clients {
		if err := c.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func newProducerConfig(version string, batchedAsync bool) *sarama.Config {
	saramaCfg := sarama.NewConfig()
	if version != "" {
		if kv, err := sarama.ParseKafkaVersion(version); err == nil {
			saramaCfg.Version = kv
		} else {
			log.Warnf("kafka parse version %q failed, fallback to default: %v", version, err)
		}
	}
	// 收紧网络超时，避免 Broker 故障导致业务协程长时间卡死
	saramaCfg.Net.DialTimeout = 5 * time.Second
	saramaCfg.Net.ReadTimeout = 10 * time.Second
	saramaCfg.Net.WriteTimeout = 10 * time.Second
	saramaCfg.Metadata.Retry.Max = 3
	saramaCfg.Metadata.Retry.Backoff = 250 * time.Millisecond
	saramaCfg.Metadata.RefreshFrequency = 5 * time.Minute

	saramaCfg.Producer.RequiredAcks = sarama.WaitForLocal
	saramaCfg.Producer.Timeout = 10 * time.Second
	saramaCfg.Producer.Retry.Max = 3
	saramaCfg.Producer.Retry.Backoff = 200 * time.Millisecond
	saramaCfg.Producer.Compression = sarama.CompressionLZ4
	saramaCfg.ChannelBufferSize = 2048
	saramaCfg.Producer.Return.Errors = true
	if batchedAsync {
		saramaCfg.Producer.Return.Successes = false
		saramaCfg.Producer.Flush.Frequency = 10 * time.Millisecond
		saramaCfg.Producer.Flush.Messages = 500
		saramaCfg.Producer.Flush.Bytes = 512 * 1024
		saramaCfg.Producer.Flush.MaxMessages = 2000
	} else {
		saramaCfg.Producer.Return.Successes = true
	}
	return saramaCfg
}

func initializeKafkaClient(hosts, version string) *KafkaProduct {
	brokerList := strings.Split(hosts, ",")
	result := &KafkaProduct{
		brokers:     brokerList,
		version:     version,
		pushTimeout: defaultAsyncPushTimeout,
		sendTimeout: defaultAsyncSendTimeout,
		closeCh:     make(chan struct{}),
	}
	saramaCfg := newProducerConfig(version, false)
	baseClient, err := sarama.NewClient(brokerList, saramaCfg)
	if err != nil {
		log.Errorf("kafka client connect error:%v", err)
		return result
	}
	result.baseClient = baseClient

	asyncProducer, err := sarama.NewAsyncProducerFromClient(baseClient)
	if err != nil {
		log.Errorf("kafka async producer init error:%v", err)
	}
	result.asyncProducer = asyncProducer

	syncProducer, err := sarama.NewSyncProducerFromClient(baseClient)
	if err != nil {
		log.Errorf("kafka sync producer init error:%v", err)
	}
	result.syncProcuder = syncProducer
	return result
}

func (kc *KafkaProduct) getOrInitPushProducer() (sarama.AsyncProducer, chan struct{}, error) {
	kc.pushMu.RLock()
	if kc.closed {
		kc.pushMu.RUnlock()
		return nil, nil, errors.New("kafka producer is closed")
	}
	if kc.pushProducer != nil {
		p, ch := kc.pushProducer, kc.closeCh
		kc.pushWG.Add(1)
		kc.pushMu.RUnlock()
		return p, ch, nil
	}
	kc.pushMu.RUnlock()

	kc.pushMu.Lock()
	defer kc.pushMu.Unlock()
	if kc.closed {
		return nil, nil, errors.New("kafka producer is closed")
	}
	if kc.closeCh == nil {
		kc.closeCh = make(chan struct{})
	}
	if kc.pushProducer != nil {
		kc.pushWG.Add(1)
		return kc.pushProducer, kc.closeCh, nil
	}
	if len(kc.brokers) == 0 {
		return nil, nil, errors.New("kafka brokers not configured")
	}
	cfg := newProducerConfig(kc.version, true)
	p, err := sarama.NewAsyncProducer(kc.brokers, cfg)
	if err != nil {
		return nil, nil, err
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for prodErr := range p.Errors() {
			log.Errorf("kafka async push failed (topic=%s): %v", prodErr.Msg.Topic, prodErr.Err)
		}
	}()
	kc.pushProducer = p
	kc.pushDone = done
	kc.pushWG.Add(1)
	return p, kc.closeCh, nil
}

func (kc *KafkaProduct) enqueuePush(in chan<- *sarama.ProducerMessage, closeCh <-chan struct{}, msg *sarama.ProducerMessage) error {
	// 快速路径：缓冲未满时直接入队，避免分配 timer
	select {
	case in <- msg:
		return nil
	default:
	}

	timeout := kc.pushTimeout
	if timeout <= 0 {
		timeout = defaultAsyncPushTimeout
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case in <- msg:
		return nil
	case <-closeCh:
		return errors.New("kafka producer is closed")
	case <-timer.C:
		return ErrKafkaPushTimeout
	}
}

// AsyncSend 提交消息并等待该消息的确认。提交后超时，消息仍可能送达。
func (kc *KafkaProduct) AsyncSend(topic, data string) (int32, int64, error) {
	if kc == nil {
		return 0, 0, errors.New("kafka async producer is not initialized")
	}
	kc.asyncMu.Lock()
	defer kc.asyncMu.Unlock()
	if kc.asyncProducer == nil {
		return 0, 0, errors.New("kafka async producer is not initialized")
	}

	timeout := kc.sendTimeout
	if timeout <= 0 {
		timeout = defaultAsyncSendTimeout
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	p := kc.asyncProducer
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(data),
	}
	// 入队前也接收迟到的回执，避免无缓冲的回执通道阻塞生产者。
	input, successes, failures := p.Input(), p.Successes(), p.Errors()
	for {
		select {
		case input <- msg:
			input = nil
		case result, ok := <-successes:
			if !ok {
				return 0, 0, errKafkaAsyncProducerClosed
			}
			if result == msg {
				return result.Partition, result.Offset, nil
			}
		case failure, ok := <-failures:
			if !ok {
				return 0, 0, errKafkaAsyncProducerClosed
			}
			log.Errorln("Produced message failure: ", failure)
			if failure.Msg == msg {
				return 0, 0, failure
			}
		case <-timer.C:
			return 0, 0, ErrKafkaSendTimeout
		}
	}
}

// AsyncPush 真正非阻塞的异步推送（后台按 10ms / 500 条自动攒批 + LZ4 压缩发送）。
// 缓冲满时最多等待 5s 即返回 ErrKafkaPushTimeout，避免 Kafka 故障拖死业务协程；
// 程序退出前建议调用 Close() 或 CloseAllKafka() 刷出缓冲。
func (kc *KafkaProduct) AsyncPush(topic, data string) error {
	if kc == nil {
		return errors.New("kafka producer is nil")
	}
	p, closeCh, err := kc.getOrInitPushProducer()
	if err != nil {
		return err
	}
	defer kc.pushWG.Done()

	return kc.enqueuePush(p.Input(), closeCh, &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(data),
	})
}

// AsyncPushBatch 批量非阻塞异步推送（带超时保护，防止 Broker 异常时永久阻塞）
func (kc *KafkaProduct) AsyncPushBatch(topic string, dataList []string) error {
	if kc == nil {
		return errors.New("kafka producer is nil")
	}
	if len(dataList) == 0 {
		return nil
	}
	p, closeCh, err := kc.getOrInitPushProducer()
	if err != nil {
		return err
	}
	defer kc.pushWG.Done()

	in := p.Input()
	for _, data := range dataList {
		if err := kc.enqueuePush(in, closeCh, &sarama.ProducerMessage{
			Topic: topic,
			Value: sarama.StringEncoder(data),
		}); err != nil {
			return err
		}
	}
	return nil
}

// 发送消息(同步)
func (kc *KafkaProduct) SyncSend(topic, data string) (int32, int64, error) {
	if kc == nil {
		return 0, 0, errors.New("kafka sync producer is not initialized")
	}
	kc.pushMu.RLock()
	sp := kc.syncProcuder
	kc.pushMu.RUnlock()
	if sp == nil {
		return 0, 0, errors.New("kafka sync producer is not initialized")
	}
	partition, offset, err := sp.SendMessage(&sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(data),
	})
	return partition, offset, err
}

// SyncSendBatch 批量同步发送（单次调用批量提交给 Broker 并等待确认，显著减少 RTT）
func (kc *KafkaProduct) SyncSendBatch(topic string, dataList []string) error {
	if kc == nil {
		return errors.New("kafka sync producer is not initialized")
	}
	kc.pushMu.RLock()
	sp := kc.syncProcuder
	kc.pushMu.RUnlock()
	if sp == nil {
		return errors.New("kafka sync producer is not initialized")
	}
	if len(dataList) == 0 {
		return nil
	}
	msgs := make([]*sarama.ProducerMessage, len(dataList))
	for i, data := range dataList {
		msgs[i] = &sarama.ProducerMessage{
			Topic: topic,
			Value: sarama.StringEncoder(data),
		}
	}
	return sp.SendMessages(msgs)
}

func (kc *KafkaProduct) Close() error {
	if kc == nil {
		return nil
	}
	var firstErr error

	kc.pushMu.Lock()
	alreadyClosed := kc.closed
	kc.closed = true
	if !alreadyClosed && kc.closeCh != nil {
		close(kc.closeCh)
	}
	pushProd := kc.pushProducer
	pushDone := kc.pushDone
	kc.pushProducer = nil
	kc.pushMu.Unlock()

	// 等待在途 AsyncPush 退出后再关闭底层 producer，避免向已关闭通道写入导致 panic
	kc.pushWG.Wait()
	if pushProd != nil {
		if err := pushProd.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		if pushDone != nil {
			<-pushDone
		}
	}

	kc.asyncMu.Lock()
	asyncProd := kc.asyncProducer
	kc.asyncProducer = nil
	kc.asyncMu.Unlock()
	if asyncProd != nil {
		if err := asyncProd.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}

	kc.pushMu.Lock()
	syncProd := kc.syncProcuder
	kc.syncProcuder = nil
	baseCli := kc.baseClient
	kc.baseClient = nil
	kc.pushMu.Unlock()
	if syncProd != nil {
		if err := syncProd.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if baseCli != nil {
		if err := baseCli.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func newConsumerConfig(kfversion sarama.KafkaVersion) *sarama.Config {
	saramaConfig := sarama.NewConfig()
	saramaConfig.Version = kfversion
	saramaConfig.Net.DialTimeout = 5 * time.Second
	saramaConfig.Net.ReadTimeout = 10 * time.Second
	saramaConfig.Net.WriteTimeout = 10 * time.Second
	saramaConfig.Consumer.Return.Errors = true
	saramaConfig.Consumer.Retry.Backoff = 5 * time.Second
	saramaConfig.Consumer.Group.Heartbeat.Interval = 3 * time.Second
	saramaConfig.Consumer.Group.Session.Timeout = 20 * time.Second
	saramaConfig.Consumer.Group.Rebalance.GroupStrategies = []sarama.BalanceStrategy{sarama.BalanceStrategySticky}
	return saramaConfig
}

func SetupKafkaConsumer(ctx context.Context, topic, groupID string, handler sarama.ConsumerGroupHandler, name ...string) error {
	if len(topic) == 0 || len(groupID) == 0 {
		return errors.New("SetupKafkaConsumer kafka topic or groupID is empty")
	}
	//读取配置
	var mapredisSetting = make(map[string]Settings, 0)
	if err := config.Load("kafka", &mapredisSetting); err != nil {
		return errors.New("SetupKafkaConsumer kafka load config failed")
	}
	var tmpName string
	if len(name) == 0 {
		tmpName = "default"
	} else {
		tmpName = name[0]
	}
	v, ok := mapredisSetting[tmpName]
	if !ok {
		return errors.New("SetupKafkaConsumer kafka config " + tmpName + " not found!")
	}
	kfversion, err := sarama.ParseKafkaVersion(v.Version) // Version 必须大于等于V0_10_2_0
	if err != nil {
		return errors.New("SetupKafkaConsumer ParseKafkaVersion err:" + err.Error())
	}
	//初始化kafka配置
	saramaConfig := newConsumerConfig(kfversion)

	group, err := sarama.NewConsumerGroup(strings.Split(v.Host, ","), groupID, saramaConfig) // 开始连接kafka服务器
	if err != nil {
		return errors.New("SetupKafkaConsumer connect kafka failed,err:" + err.Error())
	}

	errDone := make(chan struct{})
	go func() {
		defer close(errDone)
		for cgErr := range group.Errors() {
			log.Errorf("mq SetupKafkaConsumer group err (topic=%s group=%s): %v", topic, groupID, cgErr)
		}
	}()
	defer func() {
		_ = group.Close()
		<-errDone
	}()

	//for是应对 consumer rebalance，失败时采用指数退避防止刷日志/重连风暴
	topics := []string{topic}
	backoff := time.Second
	const maxBackoff = 5 * time.Second
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// 启动kafka消费组模式，消费的逻辑在上面的 ConsumeClaim 这个方法里
		err := group.Consume(ctx, topics, handler)
		if err == nil {
			backoff = time.Second
			continue
		}
		log.Errorf("mq SetupKafkaConsumer consume err (topic=%s group=%s): %v", topic, groupID, err)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		if backoff < maxBackoff {
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
		}
	}
}
