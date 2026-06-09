# mq组件使用说明

## 一.kafka组件

### 1.添加配置项

> 在config.json中添加配置项，配置格式如下：<br>

```
"kafka": {
    "default": {
        "host": "192.168.0.114:9092,192.168.0.123:9092,192.168.0.124:9092",
        "version": "2.3.1"
    },
    "kafakab": {
        "host": "192.168.0.114:9092,192.168.0.123:9092,192.168.0.124:9092",
        "version": "2.3.1"
    }
}
```

> 配置项目中至少有一个键值为default的配置，否则初始化会报错<br>
> 其中host参数是kafka服务地址，集群使用逗号隔开。version参数是kafka版本（消费组使用）；

### 1.向kafk发送消息

### （1）通过配置文件初始化

> 在main函数中添加初始化语句

```
import 	"github.com/YaooGo/common/mq"

func main() {
    ......
    mq.KafkaProductSetup()
    ......
}
```

> 初始化语句必须在log和config初始化语句之后

#### (2)发送消息

```
import 	"github.com/YaooGo/common/mq"

//异步发送实例
func kafka1() {
  mqClient, err := mq.NewKafkaProduct()  //获取配置中名称为default的生产者实例
  if err != nil {
    fmt.Println(err)
    return
  }
  for i := 0; i < 20; i++ {
    fmt.Println("异步发送：", i)
    messeage := "异步发送test " + strconv.Itoa(i)
    par, off, err := mqClient.AsyncSend("test0128", messeage)
    fmt.Println(par, off, err)
    if err != nil {
      fmt.Println(err)
    }
  }
}

//同步发送示例
func kafka2() {
  fmt.Println("同步发送开始")
  mqClient, err := mq.NewKafkaProduct("kafakab") //获取配置中名称为kafakab的生产者实例
  if err != nil {
    fmt.Println(err)
    return
  }
  for i := 20; i < 40; i++ {
    fmt.Println("同步发送：", i)
    messeage := "同步发送test " + strconv.Itoa(i)
    par, off, err := mqClient.SyncSend("test0128", messeage)
    fmt.Println(par, off, err)
    if err != nil {
      fmt.Println(err)
    }
  }
}
```

### 2.接收kafka消息(消费组模式)

```
import (
	"github.com/YaooGo/common/mq"
)

//声明一个继承sarama.ConsumerGroupHandler接口的结构体
//该结构体必须有Setup、Cleanup、ConsumeClaim三个方法
type DynamicSyncHandler struct {
}

func (DynamicSyncHandler) Setup(_ sarama.ConsumerGroupSession) error {
	return nil
}

func (DynamicSyncHandler) Cleanup(_ sarama.ConsumerGroupSession) error {
	return nil
}

// 这个方法用来消费消息的
func (h DynamicSyncHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	// 获取消息
	for msg := range claim.Messages() {
		log.Info("ConsumeClaim receive message topic:%q,partition:%d,offset:%d,msgkey:%s,msgvalue:%s \n", msg.Topic, msg.Partition, msg.Offset, string(msg.Key), string(msg.Value))

		/**
		**注：此处写处理消息的代码
		**/

		// 将消息标记为已使用
		sess.MarkMessage(msg, "")
	}
	return nil
}

//启动kafka监听
func main() {
	ctx := context.Background()
	handler := DynamicSyncHandler{}
	//参数分别为上下分、topic名称、组名称（自己起）、回调结构体、使用的配置项
	err := mq.SetupKafkaConsumer(ctx, "dynamic_sync", "flowanalysis", handler, "default")
	if err != nil {
		log.Info("DynamicSync,err:", err)
	}
}

```

## 二.rabbitmq组件

### 1.添加配置项

> 在config.json中添加配置项，配置格式如下：<br>

```
"rabbitmq":{
    "url":"amqp://user:password@127.0.0.1:5672/palm",
    "appid": "decision"
}
```

> 其中url代表rabbitmq链接地址,user表示用户名,password表示密码,127.0.0.1:5672表示ip和端口；
> appid表示该模块唯一的应用id,可自行定义

### 2.通过topic模式向rabbitmq发送消息

```
import (
	"github.com/YaooGo/common/mq"
)

func Productmsg(msgBody string) error {
	exChangeName := "gwtextexchange"
	routingKeyName := "gwtestrounkey"
	correlationId := "1"
	replyTo := "3"
	err := mq.NewRabbitMQ().RabbitmqTopicProducer(exChangeName, routingKeyName, correlationId, replyTo, msgBody)
	if err != nil {
		return err
	}
	return nil
}
```

### 3.通过topic模式接收rabbitmq消息

```
import (

)
import (
    "github.com/YaooGo/common/mq"
	"fmt"
	"github.com/streadway/amqp"
)

const (
	EXCHANGENAME   = "gwtextexchange"
	QUEUENAME      = "gwtestqueue"
	ROUTINGKEYNAME = "gwtestrounkey"
)

func TaskQueue() {
	defer func() {
		if err := recover(); err != nil {
			fmt.Printf("%s\n", err)
		}
	}()
	err := mq.NewRabbitMQ().RabbitmqTopicConsumer(EXCHANGENAME, QUEUENAME, ROUTINGKEYNAME, TaskQueueHandel)
	if err != nil {
		fmt.Println(err)
	}
}

func TaskQueueHandel(message *amqp.Delivery) {
	defer message.Ack(true)
	fmt.Println(string(message.Body))
}
```
