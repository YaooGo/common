# common

Go 后端常用基础组件库，采用多模块（Multi-module）结构管理，支持按需单独引入。

- **Go 版本要求**：Go 1.26.0+
- **模块路径**：`github.com/YaooGo/common/<module>`

## 组件列表

| 组件 | 模块路径 | 说明 | 文档 |
| :--- | :--- | :--- | :--- |
| `config` | `github.com/YaooGo/common/config` | JSON 配置文件加载与常用服务配置读取 | [config/README.md](./config/README.md) |
| `logger` | `github.com/YaooGo/common/logger` | 基于 Logrus + `file-rotatelogs` 的按天/按大小切割日志组件 | [logger/README.md](./logger/README.md) |
| `mysql` | `github.com/YaooGo/common/mysql` | 基于 GORM v2 的 MySQL 组件，支持主从读写分离、多数据源与事务上下文 | [mysql/README.md](./mysql/README.md) |
| `redis` | `github.com/YaooGo/common/redis` | 基于 `go-redis/v8` 的 Redis 组件，支持单机与集群、多实例管理 | [redis/README.md](./redis/README.md) |
| `clickhouse` | `github.com/YaooGo/common/clickhouse` | 基于 GORM 的 ClickHouse 组件，支持连接池配置与优雅关闭 | [clickhouse/README.md](./clickhouse/README.md) |
| `elastic` | `github.com/YaooGo/common/elastic` | 基于 `olivere/elastic` v6 的 Elasticsearch 客户端管理 | [elastic/README.md](./elastic/README.md) |
| `mq` | `github.com/YaooGo/common/mq` | 消息队列组件，封装 Kafka（Sarama）与 RabbitMQ（AMQP）生产/消费能力 | [mq/README.md](./mq/README.md) |
| `httpclient` | `github.com/YaooGo/common/httpclient` | HTTP 客户端封装，支持连接池复用、JSON/Form 提交、超时与配置化服务地址 | [httpclient/README.md](./httpclient/README.md) |
| `file` | `github.com/YaooGo/common/file` | 文件基础操作及 CSV 读写工具（自动处理 UTF-8 BOM 与 GBK 转码） | [file/README.md](./file/README.md) |
| `server` | `github.com/YaooGo/common/server` | Gin 请求上下文透传、统一响应封装、文件下载与结构体字段拷贝 | [server/README.md](./server/README.md) |

## 安装方式

每个子目录都是独立的 Go Module，可按需单独安装：

```bash
go get github.com/YaooGo/common/config@latest
go get github.com/YaooGo/common/logger@latest
go get github.com/YaooGo/common/mysql@latest
go get github.com/YaooGo/common/redis@latest
go get github.com/YaooGo/common/clickhouse@latest
go get github.com/YaooGo/common/elastic@latest
go get github.com/YaooGo/common/mq@latest
go get github.com/YaooGo/common/httpclient@latest
go get github.com/YaooGo/common/file@latest
go get github.com/YaooGo/common/server@latest
```

## 快速开始

多数基础设施组件依赖 `config` 与 `logger`，建议在程序入口按如下顺序初始化，并在退出时优雅关闭连接：

```go
package main

import (
	"log"

	"github.com/YaooGo/common/clickhouse"
	"github.com/YaooGo/common/config"
	"github.com/YaooGo/common/logger"
	"github.com/YaooGo/common/mq"
	"github.com/YaooGo/common/mysql"
	"github.com/YaooGo/common/redis"
)

func main() {
	// 1. 优先初始化配置
	if err := config.NewConfig("./config.json"); err != nil {
		log.Fatalf("init config failed: %v", err)
	}

	// 2. 初始化日志
	if err := logger.Setup(); err != nil {
		log.Fatalf("init logger failed: %v", err)
	}

	// 3. 按需初始化数据存储与消息队列组件
	if err := mysql.SetupWithError(); err != nil {
		log.Fatalf("init mysql failed: %v", err)
	}
	defer mysql.Close()

	if err := redis.SetupWithError(); err != nil {
		log.Fatalf("init redis failed: %v", err)
	}
	defer redis.Close()

	if _, err := clickhouse.Setup(); err != nil {
		log.Fatalf("init clickhouse failed: %v", err)
	}
	defer clickhouse.Close()

	if err := mq.KafkaProductSetupWithError(); err != nil {
		log.Fatalf("init kafka failed: %v", err)
	}
	defer mq.CloseAllKafka()
}
```

## 配置文件参考

各组件共用同一份 `config.json`，按实际使用的组件填写对应字段即可：

```json
{
  "host": "127.0.0.1",
  "port": "8080",
  "debugMode": false,
  "grpcport": "9090",
  "logfile": {
    "path": "./log",
    "name": "app",
    "maxage": 14,
    "maxsize": 500
  },
  "mysql_debug": false,
  "mysql": [
    {
      "name": "default",
      "master": "root:your_password@tcp(127.0.0.1:3306)/demo?charset=utf8mb4&parseTime=True&loc=Local",
      "slaves": [
        "root:your_password@tcp(127.0.0.1:3306)/demo?charset=utf8mb4&parseTime=True&loc=Local"
      ],
      "max_idle_conns": 10,
      "max_open_conns": 32,
      "conn_max_idle_sec": 300,
      "conn_max_life_sec": 1800
    }
  ],
  "redis": {
    "default": {
      "default": "redis://:your_password@127.0.0.1:6379/0?dial_timeout=3s&read_timeout=3s&max_retries=2"
    }
  },
  "clickhouse": "clickhouse://default:your_password@127.0.0.1:9000/default?dial_timeout=5s&max_execution_time=60",
  "clickhouse_pool": {
    "max_idle_conns": 5,
    "max_open_conns": 20,
    "conn_max_idle_sec": 120,
    "conn_max_life_sec": 600
  },
  "elastic": {
    "default": ["http://127.0.0.1:9200"]
  },
  "kafka": {
    "default": {
      "host": "127.0.0.1:9092",
      "version": "2.3.1"
    }
  },
  "rabbitmq": {
    "url": "amqp://user:password@127.0.0.1:5672/vhost",
    "appid": "demo-service"
  },
  "client": {
    "service_demo": {
      "base_uri": "http://127.0.0.1:8081",
      "timeout": 10
    }
  }
}
```
