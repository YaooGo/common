package mq

import (
	"errors"
	"github.com/YaooGo/common/config"
	"github.com/streadway/amqp"
	"log"
	"sync"
	"time"
)

type RabbitMQ struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
	appID   string
	pubMu   sync.Mutex
}

type RabbitmqSettings struct {
	Url   string `json:"url"`
	Appid string `json:"appid"`
}

var (
	rabbitMQ RabbitMQ
	dbsMutex sync.RWMutex
)

func dialRabbitMQ() (*amqp.Connection, *amqp.Channel, string, error) {
	var setting RabbitmqSettings
	if err := config.Load("rabbitmq", &setting); err != nil {
		return nil, nil, "", errors.New("rabbitmq load config failed: " + err.Error())
	}
	conn, err := amqp.Dial(setting.Url)
	if err != nil {
		return nil, nil, "", err
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, nil, "", err
	}
	return conn, ch, setting.Appid, nil
}

func RabbitMQSetup() {
	conn, ch, appID, err := dialRabbitMQ()
	if err != nil {
		log.Println("init RabbitMQ fail:", err)
		panic(err)
	}
	dbsMutex.Lock()
	defer dbsMutex.Unlock()
	rabbitMQ.Conn = conn
	rabbitMQ.Channel = ch
	rabbitMQ.appID = appID
}

func NewRabbitMQ() *RabbitMQ {
	dbsMutex.RLock()
	ready := rabbitMQ.Channel != nil
	dbsMutex.RUnlock()
	if ready {
		return &rabbitMQ
	}
	RabbitMQSetup()
	return &rabbitMQ
}

func (mq *RabbitMQ) Close() error {
	dbsMutex.Lock()
	defer dbsMutex.Unlock()
	var firstErr error
	// 关闭 RabbitMQ 连接和通道
	if mq.Channel != nil {
		if err := mq.Channel.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		mq.Channel = nil
	}
	if mq.Conn != nil {
		if err := mq.Conn.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		mq.Conn = nil
	}
	return firstErr
}

type ConsumerCallback func(data *amqp.Delivery)

func (r *RabbitMQ) RabbitmqTopicConsumer(exchangeName, queueName, routingKeyName string, callback ConsumerCallback) error {
	for {
		dbsMutex.RLock()
		ch := r.Channel
		dbsMutex.RUnlock()
		if ch == nil {
			return errors.New("rabbitmq channel is not initialized")
		}

		err := ch.ExchangeDeclare(
			exchangeName,       // exchange
			amqp.ExchangeTopic, // type
			false,              // durable
			false,              // autoDelete
			false,              // internal
			false,              // noWait
			nil,                // args
		)
		if err != nil {
			return err
		}
		// 声明队列，没有则创建
		_, err = ch.QueueDeclare(
			queueName, // 队列名
			false,     // 是否持久化
			false,     // 是否自动删除
			false,     // 是否为排他队列
			false,     // 是否阻塞
			nil,       // 额外属性
		)
		if err != nil {
			return err
		}
		err = ch.QueueBind(
			queueName,      // queue name
			routingKeyName, // routing key
			exchangeName,   // exchange
			false,          // no-wait
			nil,
		)
		if err != nil {
			return err
		}
		deliveries, err := ch.Consume(
			queueName, // 队列名
			"",        // 消费者名
			false,     // 是否自动应答
			false,     // 是否排他
			false,     // no-local
			true,      // no-wait
			nil,       // 额外属性
		)
		if err != nil {
			return err
		}

		for message := range deliveries {
			msg := message
			callback(&msg)
		}

		// deliveries 关闭，说明 channel/conn 已断开，尝试重连并重新消费
		log.Println("rabbitmq deliveries channel closed, attempting to reconnect...")
		for {
			time.Sleep(2 * time.Second)
			conn, newCh, appID, dialErr := dialRabbitMQ()
			if dialErr != nil {
				log.Println("rabbitmq reconnect failed:", dialErr)
				continue
			}
			dbsMutex.Lock()
			r.Conn = conn
			r.Channel = newCh
			r.appID = appID
			dbsMutex.Unlock()
			log.Println("rabbitmq reconnected successfully")
			break
		}
	}
}

func (r *RabbitMQ) RabbitmqTopicProducer(exChangeName, routingKeyName, correlationId, replyTo, msgBody string) error {
	dbsMutex.RLock()
	ch := r.Channel
	appID := r.appID
	dbsMutex.RUnlock()
	if ch == nil {
		return errors.New("rabbitmq channel is not initialized")
	}
	r.pubMu.Lock()
	defer r.pubMu.Unlock()
	err := ch.Publish(
		exChangeName,   // 交换器名
		routingKeyName, // routing key
		false,          // mandatory
		false,          // immediate
		amqp.Publishing{
			Body:          []byte(msgBody), // 消息内容
			AppId:         appID,
			Timestamp:     time.Now(),
			Type:          "request",
			CorrelationId: correlationId,
			ReplyTo:       replyTo,
		})
	if err != nil {
		return err
	}
	return nil
}
