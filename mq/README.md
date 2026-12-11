# mq 消息队列组件

`github.com/YaooGo/common/mq` 封装了 Kafka（基于 `github.com/Shopify/sarama`）和 RabbitMQ（基于 `github.com/streadway/amqp`）的生产与消费能力。

---

## 一、Kafka 组件

### 1. 添加配置项

在 `config.json` 中添加 `kafka` 配置项（详见 [config 组件文档](../config/README.md)）：

```json
{
  "kafka": {
    "default": {
      "host": "127.0.0.1:9092,127.0.0.1:9093,127.0.0.1:9094",
      "version": "2.3.1"
    },
    "kafka_b": {
      "host": "127.0.0.1:9092",
      "version": "2.3.1"
    }
  }
}
```

> 说明：
> - 顶层 `kafka` 对象中**至少需要包含**键名为 `default` 的配置项，否则初始化生产者会失败。
> - `host`：Kafka Broker 地址，集群多个地址使用英文逗号 `,` 分隔。
> - `version`：Kafka 协议版本（消费组模式要求 `>= 0.10.2.0`）。

### 2. Kafka 生产者

#### （1）初始化与关闭

在 `main` 函数中初始化（必须在 `config` 和 `logger` 初始化之后），并在程序退出前调用 `mq.CloseAllKafka()` 刷出缓冲并关闭连接：

```go
package main

import (
	"log"

	"github.com/YaooGo/common/config"
	"github.com/YaooGo/common/logger"
	"github.com/YaooGo/common/mq"
)

func main() {
	if err := config.NewConfig("./config.json"); err != nil {
		log.Fatalf("init config failed: %v", err)
	}
	if err := logger.Setup(); err != nil {
		log.Fatalf("init logger failed: %v", err)
	}

	// 推荐使用 KafkaProductSetupWithError，避免直接 panic
	if err := mq.KafkaProductSetupWithError(); err != nil {
		log.Fatalf("init kafka producer failed: %v", err)
	}
	defer mq.CloseAllKafka()

	// 或使用兼容接口（初始化失败会 panic）：
	// mq.KafkaProductSetup()
}
```

#### （2）发送方式说明

通过 `mq.NewKafkaProduct(name ...string)` 获取指定实例（不传参默认取 `"default"`），支持以下发送方式：

| 方法 | 说明 |
| :--- | :--- |
| `AsyncPush(topic, data string) error` | **高吞吐非阻塞异步推送**（推荐）：后台按 10ms / 500 条 / 512KB 自动攒批 + LZ4 压缩；缓冲满时最多等待 5s 返回 `ErrKafkaPushTimeout`，避免拖死业务协程 |
| `AsyncPushBatch(topic string, dataList []string) error` | 批量非阻塞异步推送（带背压超时保护） |
| `AsyncSend(topic, data string) (int32, int64, error)` | 提交消息并等待当前消息确认，返回 `partition` 与 `offset`（超时 30s 返回 `ErrKafkaSendTimeout`） |
| `SyncSend(topic, data string) (int32, int64, error)` | 同步发送单条消息并等待确认，返回 `partition` 与 `offset` |
| `SyncSendBatch(topic string, dataList []string) error` | 批量同步发送，单次批量提交并等待确认，减少网络 RTT |
| `Close() error` | 刷出缓冲并关闭当前生产者实例 |

使用示例：

```go
import (
	"fmt"
	"strconv"

	"github.com/YaooGo/common/mq"
)

// 高吞吐非阻塞异步推送示例（推荐）
func kafkaAsyncPushDemo() {
	client, err := mq.NewKafkaProduct() // 默认获取 "default" 实例
	if err != nil {
		fmt.Println(err)
		return
	}
	for i := 0; i < 20; i++ {
		msg := "async push message " + strconv.Itoa(i)
		if err := client.AsyncPush("demo_topic", msg); err != nil {
			fmt.Println("push failed:", err)
		}
	}
}

// 同步发送示例（指定实例名）
func kafkaSyncSendDemo() {
	client, err := mq.NewKafkaProduct("kafka_b")
	if err != nil {
		fmt.Println(err)
		return
	}
	for i := 0; i < 20; i++ {
		msg := "sync send message " + strconv.Itoa(i)
		partition, offset, err := client.SyncSend("demo_topic", msg)
		if err != nil {
			fmt.Println("sync send failed:", err)
			continue
		}
		fmt.Printf("sent to partition=%d offset=%d\n", partition, offset)
	}
}
```

### 3. Kafka 消费者（消费组模式）

```go
func SetupKafkaConsumer(ctx context.Context, topic, groupID string, handler sarama.ConsumerGroupHandler, name ...string) error
```

- `ctx`：上下文（取消 `ctx` 可优雅停止消费循环）。
- `topic`：订阅的 Topic 名称。
- `groupID`：消费组名称。
- `handler`：实现 `sarama.ConsumerGroupHandler` 接口的结构体。
- `name`：可选，对应 `config.json` 中 `kafka` 的实例名，默认 `"default"`。

> 内置 Sticky 重平衡策略与消费异常指数退避重连（1s ~ 5s），消费组错误日志自动输出。

使用示例：

```go
package main

import (
	"context"

	"github.com/Shopify/sarama"
	"github.com/YaooGo/common/mq"
	log "github.com/sirupsen/logrus"
)

// 实现 sarama.ConsumerGroupHandler 接口（Setup / Cleanup / ConsumeClaim）
type DynamicSyncHandler struct{}

func (DynamicSyncHandler) Setup(_ sarama.ConsumerGroupSession) error {
	return nil
}

func (DynamicSyncHandler) Cleanup(_ sarama.ConsumerGroupSession) error {
	return nil
}

func (DynamicSyncHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		log.Infof(
			"ConsumeClaim receive message topic=%q partition=%d offset=%d key=%s value=%s",
			msg.Topic, msg.Partition, msg.Offset, string(msg.Key), string(msg.Value),
		)

		// 在此处编写业务处理逻辑

		// 标记消息已消费
		sess.MarkMessage(msg, "")
	}
	return nil
}

func startConsumer(ctx context.Context) {
	handler := DynamicSyncHandler{}
	if err := mq.SetupKafkaConsumer(ctx, "dynamic_sync", "demo_group", handler, "default"); err != nil {
		log.Errorf("SetupKafkaConsumer exited: %v", err)
	}
}
```

---

## 二、RabbitMQ 组件

### 1. 添加配置项

在 `config.json` 中添加 `rabbitmq` 配置项：

```json
{
  "rabbitmq": {
    "url": "amqp://user:password@127.0.0.1:5672/vhost",
    "appid": "demo-service"
  }
}
```

- `url`：RabbitMQ AMQP 连接地址（包含用户名、密码、主机、端口与 vhost）。
- `appid`：当前应用标识，发布消息时会写入 `amqp.Publishing.AppId`。

### 2. 初始化与关闭

可在程序启动时调用 `mq.RabbitMQSetup()` 初始化（若未显式初始化，首次调用 `mq.NewRabbitMQ()` 时也会自动初始化），退出时调用 `Close()` 释放连接：

```go
mq.RabbitMQSetup()
defer mq.NewRabbitMQ().Close()
```

### 3. Topic 模式发送消息

```go
import (
	"github.com/YaooGo/common/mq"
)

func PublishMessage(msgBody string) error {
	exchangeName := "demo_exchange"
	routingKey := "demo.routing.key"
	correlationID := "req-1"
	replyTo := "reply_queue"
	return mq.NewRabbitMQ().RabbitmqTopicProducer(exchangeName, routingKey, correlationID, replyTo, msgBody)
}
```

### 4. Topic 模式消费消息

`RabbitmqTopicConsumer` 采用手动应答（`autoAck=false`），并在底层通道断开时自动重连并恢复消费。回调函数中处理完毕后需手动调用 `message.Ack(false)`：

```go
import (
	"fmt"

	"github.com/YaooGo/common/mq"
	"github.com/streadway/amqp"
)

const (
	exchangeName = "demo_exchange"
	queueName    = "demo_queue"
	routingKey   = "demo.routing.key"
)

func StartRabbitConsumer() {
	if err := mq.NewRabbitMQ().RabbitmqTopicConsumer(exchangeName, queueName, routingKey, handleMessage); err != nil {
		fmt.Println("rabbitmq consumer error:", err)
	}
}

func handleMessage(message *amqp.Delivery) {
	defer func() {
		_ = message.Ack(false)
	}()
	fmt.Println("received:", string(message.Body))
}
```
