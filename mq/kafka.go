package mq

import (
	"context"
	"errors"
	"github.com/Shopify/sarama"
	log "github.com/sirupsen/logrus"
	"gitlabee.4dogs.cn/common/config"
	"strings"
	"sync"
	"time"
)

var (
	kafkaProcuctClient = make(map[string]KafkaProduct, 0)
	dbMutex            sync.RWMutex
)

type Settings struct {
	Host    string `json:"host"`
	Version string `json:"version"`
}

type KafkaProduct struct {
	asyncProducer sarama.AsyncProducer
	syncProcuder  sarama.SyncProducer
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
	if !ok {
		return nil, errors.New(" cannot be found " + name[0] + " kafka product client")
	}
	return &productclient, nil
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
		kafkaProcuctClient[k] = initializeKafkaClient(v.Host)
		log.Infof("Init kafka key:" + k + " addr:" + v.Host)
	}
}

func initializeKafkaClient(hosts string) KafkaProduct {
	dbMutex.Lock()
	defer dbMutex.Unlock()
	var resutl KafkaProduct
	brokerList := strings.Split(hosts, ",")
	config := sarama.NewConfig()
	//config.Producer.Partitioner = sarama.NewRandomPartitioner //Partitioner分区   新选出一个partition
	//NoResponse不会发送任何响应，TCP ACK就是您得到的全部。
	//WaitForLocal只等待本地提交成功，然后再响应。(默认)
	//WaitForAll在响应之前等待所有同步副本提交。通过“min.insync.replicates”配置键在代理上配置最小数量的同步副本。
	//config.Producer.RequiredAcks = sarama.WaitForAll // 发送完数据需要leader和follow都确认
	config.Producer.Return.Successes = true //成功交付的消息将在success channel返回,RequiredAcks不能是NoResponse
	config.Producer.Return.Errors = true    //RequiredAcks不能是NoResponse
	asyncProducer, err := sarama.NewAsyncProducer(brokerList, config)
	if err != nil {
		log.Println("kafka connect error:%v", err.Error())
	}
	resutl.asyncProducer = asyncProducer
	syncProducer, err := sarama.NewSyncProducer(brokerList, config)
	if err != nil {
		log.Println("kafka connect error:%v", err.Error())
	}
	resutl.syncProcuder = syncProducer
	return resutl
}

// 发送消息(异步)
func (kc *KafkaProduct) AsyncSend(topic, data string) (int32, int64, error) {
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

// 发送消息(同步)
func (kc *KafkaProduct) SyncSend(topic, data string) (int32, int64, error) {
	partition, offset, err := kc.syncProcuder.SendMessage(&sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(data),
	})
	return partition, offset, err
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
	//for是应对 consumer rebalance
	for {
		// 需要监听的主题
		topics := []string{topic}
		// 启动kafka消费组模式，消费的逻辑在上面的 ConsumeClaim 这个方法里
		err := group.Consume(ctx, topics, handler)
		if err != nil {
			log.Info("mq SetupKafkaConsumer consume err:", err)
		}
	}
}
