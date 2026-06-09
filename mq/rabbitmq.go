package mq

import (
	"github.com/streadway/amqp"
	"gitlabee.4dogs.cn/common/config"
	"log"
	"reflect"
	"sync"
	"time"
)

type RabbitMQ struct {
	Conn    *amqp.Connection
	Channel *amqp.Channel
}

type RabbitmqSettings struct {
	Url   string `json:"url"`
	Appid string `json:"appid"`
}

var (
	rabbitMQ RabbitMQ
	dbsMutex sync.RWMutex
)

func RabbitMQSetup() {
	dbsMutex.Lock()
	defer dbsMutex.Unlock()

	var mapredisSetting RabbitmqSettings
	if err := config.Load("rabbitmq", &mapredisSetting); err != nil {
		log.Panic("rabbitmq load config failed")
	}
	conn, err := amqp.Dial(mapredisSetting.Url)
	if err != nil {
		log.Println("dial RabbitMQ fail")
		panic(err)
	}
	ch, err := conn.Channel()
	if err != nil {
		log.Println("conn RabbitMQ channel fail")
		panic(err)
	}
	rabbitMQ.Conn = conn
	rabbitMQ.Channel = ch
}

func NewRabbitMQ() *RabbitMQ {
	if rabbitMQ.Channel != nil {
		return &rabbitMQ
	} else {
		RabbitMQSetup()
	}
	return &rabbitMQ
}

func (mq *RabbitMQ) Close() error {
	// 关闭 RabbitMQ 连接和通道
	if mq.Channel != nil {
		err := mq.Channel.Close()
		if err != nil {
			return err
		}
	}
	if mq.Conn != nil {
		err := mq.Conn.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// 0表示channel未关闭，1表示channel已关闭
func checkRabbitClosed(ch amqp.Channel) int64 {
	d := reflect.ValueOf(ch)
	i := d.FieldByName("closed").Int()
	return i
}

type ConsumerCallback func(data *amqp.Delivery)

func (r *RabbitMQ) RabbitmqTopicConsumer(exchangeName, queueName, routingKeyName string, callback ConsumerCallback) error {
	err := r.Channel.ExchangeDeclare(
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
	// 队列名称、是否持久化、所有消费者与队列断开时是否自动删除队列、是否独享(不同连接的channel能否使用该队列)
	_, err = r.Channel.QueueDeclare( // 返回的队列对象内部记录了队列的一些信息，这里没什么用
		queueName, // 队列名
		false,     // 是否持久化
		false,     // 是否自动删除(前提是至少有一个消费者连接到这个队列，之后所有与这个队列连接的消费者都断开时，才会自动删除。注意：生产者客户端创建这个队列，或者没有消费者客户端与这个队列连接时，都不会自动删除这个队列)
		false,     // 是否为排他队列（排他的队列仅对“首次”声明的conn可见[一个conn中的其他channel也能访问该队列]，conn结束后队列删除）
		false,     // 是否阻塞
		nil,       // 额外属性
	)
	if err != nil {
		return err
	}
	err = r.Channel.QueueBind(
		queueName,      // queue name
		routingKeyName, // routing key
		exchangeName,   // exchange
		false,          // no-wait
		nil,
	)
	// 队列名称、consumer、auto-ack、是否独享
	// deliveries是一个管道，有消息到队列，就会消费，消费者的消息只需要从deliveries这个管道获取
	deliveries, err := r.Channel.Consume(
		queueName, // 队列名
		"",        // 消费者名，用来区分多个消费者，以实现公平分发或均等分发策略
		false,     // 是否自动应答
		false,     // 是否排他
		false,     // 是否接收只同一个连接中的消息，若为true，则只能接收别的conn中发送的消息
		true,      // 队列消费是否阻塞
		nil,       // 额外属性
	)
	if err != nil {
		return err
	}
	// 阻塞住
	for {
		select {
		case message := <-deliveries:
			closed := checkRabbitClosed(*r.Channel)
			if closed == 1 { // channel 已关闭，重连一下
				RabbitMQSetup()
			} else {
				callback(&message)
			}
		}
	}
}

func (r *RabbitMQ) RabbitmqTopicProducer(exChangeName, routingKeyName, correlationId, replyTo, msgBody string) error {
	var mapredisSetting RabbitmqSettings
	if err := config.Load("rabbitmq", &mapredisSetting); err != nil {
		log.Panic("rabbitmq load config failed")
	}
	err := r.Channel.Publish(
		exChangeName,   // 交换器名
		routingKeyName, // routing key
		false,          // 是否返回消息(匹配队列)，如果为true, 会根据binding规则匹配queue，如未匹配queue，则把发送的消息返回给发送者
		false,          // 是否返回消息(匹配消费者)，如果为true, 消息发送到queue后发现没有绑定消费者，则把发送的消息返回给发送者
		amqp.Publishing{ // 发送的消息，固定有消息体和一些额外的消息头，包中提供了封装对象
			Body:          []byte(msgBody), // 消息内容
			AppId:         mapredisSetting.Appid,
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
