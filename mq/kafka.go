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

	pushMu       sync.Mutex
	pushProducer sarama.AsyncProducer
	pushDone     chan struct{}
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

// 初始化生产者
func KafkaProductSetup() {
	var mapredisSetting = make(map[string]Settings, 0)
	if err := config.Load("kafka", &mapredisSetting); err != nil {
		log.Panic("kafka load config failed")
	}
	if _, ok := mapredisSetting["default"]; !ok {
		log.Panic("kafka config default is empty!")
	}
	for k, v := range mapredisSetting {
		client := initializeKafkaClient(v.Host, v.Version)
		dbMutex.Lock()
		kafkaProcuctClient[k] = client
		dbMutex.Unlock()
		log.Infof("Init kafka key:%s addr:%s", k, v.Host)
	}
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
		brokers: brokerList,
		version: version,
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

func (kc *KafkaProduct) getOrInitPushProducer() (sarama.AsyncProducer, error) {
	kc.pushMu.Lock()
	defer kc.pushMu.Unlock()
	if kc.closed {
		return nil, errors.New("kafka producer is closed")
	}
	if kc.pushProducer != nil {
		return kc.pushProducer, nil
	}
	if len(kc.brokers) == 0 {
		return nil, errors.New("kafka brokers not configured")
	}
	cfg := newProducerConfig(kc.version, true)
	p, err := sarama.NewAsyncProducer(kc.brokers, cfg)
	if err != nil {
		return nil, err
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
	return p, nil
}

// 发送消息(异步，等待单条确认，保持向后兼容)
func (kc *KafkaProduct) AsyncSend(topic, data string) (int32, int64, error) {
	if kc == nil || kc.asyncProducer == nil {
		return 0, 0, errors.New("kafka async producer is not initialized")
	}
	kc.asyncMu.Lock()
	defer kc.asyncMu.Unlock()
	p := kc.asyncProducer
	p.Input() <- &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(data),
	}
	select {
	case res := <-p.Successes():
		return res.Partition, res.Offset, nil
	case err := <-p.Errors():
		log.Errorln("Produced message failure: ", err)
		return 0, 0, err
	}
}

// AsyncPush 真正非阻塞的异步推送（后台按 10ms / 500 条自动攒批 + LZ4 压缩发送）。
// 适用于高吞吐日志、流量备份等无需逐条等待 ACK 的场景；程序退出前建议调用 Close() 刷出缓冲。
func (kc *KafkaProduct) AsyncPush(topic, data string) error {
	if kc == nil {
		return errors.New("kafka producer is nil")
	}
	p, err := kc.getOrInitPushProducer()
	if err != nil {
		return err
	}
	p.Input() <- &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(data),
	}
	return nil
}

// AsyncPushBatch 批量非阻塞异步推送
func (kc *KafkaProduct) AsyncPushBatch(topic string, dataList []string) error {
	if kc == nil {
		return errors.New("kafka producer is nil")
	}
	if len(dataList) == 0 {
		return nil
	}
	p, err := kc.getOrInitPushProducer()
	if err != nil {
		return err
	}
	in := p.Input()
	for _, data := range dataList {
		in <- &sarama.ProducerMessage{
			Topic: topic,
			Value: sarama.StringEncoder(data),
		}
	}
	return nil
}

// 发送消息(同步)
func (kc *KafkaProduct) SyncSend(topic, data string) (int32, int64, error) {
	if kc == nil || kc.syncProcuder == nil {
		return 0, 0, errors.New("kafka sync producer is not initialized")
	}
	partition, offset, err := kc.syncProcuder.SendMessage(&sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(data),
	})
	return partition, offset, err
}

// SyncSendBatch 批量同步发送（单次调用批量提交给 Broker 并等待确认，显著减少 RTT）
func (kc *KafkaProduct) SyncSendBatch(topic string, dataList []string) error {
	if kc == nil || kc.syncProcuder == nil {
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
	return kc.syncProcuder.SendMessages(msgs)
}

func (kc *KafkaProduct) Close() error {
	if kc == nil {
		return nil
	}
	var firstErr error

	kc.pushMu.Lock()
	kc.closed = true
	pushProd := kc.pushProducer
	pushDone := kc.pushDone
	kc.pushProducer = nil
	kc.pushMu.Unlock()
	if pushProd != nil {
		if err := pushProd.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		if pushDone != nil {
			<-pushDone
		}
	}

	if kc.asyncProducer != nil {
		if err := kc.asyncProducer.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if kc.syncProcuder != nil {
		if err := kc.syncProcuder.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if kc.baseClient != nil {
		if err := kc.baseClient.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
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
	saramaConfig := sarama.NewConfig()
	saramaConfig.Version = kfversion

	//saramaConfig.Consumer.Return.Errors = false
	//saramaConfig.Consumer.MaxWaitTime = 500 * time.Millisecond
	saramaConfig.Consumer.Retry.Backoff = 5 * time.Second
	saramaConfig.Consumer.Group.Session.Timeout = 20 * time.Second

	group, err := sarama.NewConsumerGroup(strings.Split(v.Host, ","), groupID, saramaConfig) // 开始连接kafka服务器
	if err != nil {
		return errors.New("SetupKafkaConsumer connect kafka failed,err:" + err.Error())
	}
	defer group.Close()

	//for是应对 consumer rebalance
	topics := []string{topic}
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// 启动kafka消费组模式，消费的逻辑在上面的 ConsumeClaim 这个方法里
		err := group.Consume(ctx, topics, handler)
		if err != nil {
			log.Info("mq SetupKafkaConsumer consume err:", err)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
		}
	}
}
