# config 配置组件

`github.com/YaooGo/common/config` 提供基于 JSON 文件的配置加载与并发安全读取能力，供本项目内其他基础组件（如 `logger`、`mysql`、`redis`、`clickhouse`、`elastic`、`mq`、`httpclient`）统一使用。

> 注意：当前配置加载后缓存在内存中，不支持热更新。

## 一、配置文件结构

配置文件必须为 `.json` 格式，常见字段结构如下：

```text
.
├── host                    Web 服务监听地址（默认 127.0.0.1）
├── port                    Web 服务端口（默认 8080）
├── debugMode               Gin 是否开启 debug 模式（默认 true -> debug，false -> release）
├── grpcport                gRPC 服务端口（默认 9090）
├── logfile                 日志相关配置（供 logger 组件使用）
│   ├── path                日志目录路径（默认 ./log）
│   ├── name                日志文件名前缀（默认 log）
│   ├── maxage              日志最大保留天数（默认 14）
│   └── maxsize             单个日志文件最大体积，单位 MB（默认 500）
├── mysql_debug             是否开启 GORM SQL 调试日志（默认 false）
├── mysql[]                 MySQL 数据源列表（数组）
│   ├── name                数据源名称（推荐包含 default）
│   ├── master              主库 DSN
│   ├── slaves              从库 DSN 列表
│   ├── max_idle_conns      最大空闲连接数（默认 10）
│   ├── max_open_conns      最大打开连接数（默认 32）
│   ├── conn_max_idle_sec   空闲连接最大存活秒数（默认 300）
│   └── conn_max_life_sec   连接最大生命周期秒数（默认 1800）
├── redis                   Redis 多实例配置
│   └── <instance_name>     实例名称（至少需包含 default）
│       ├── default         单机 Redis URL（与 cluster 二选一，优先使用 default）
│       ├── cluster         集群节点地址列表
│       └── password        集群密码（可选）
├── clickhouse              ClickHouse DSN
├── clickhouse_pool         ClickHouse 连接池配置（可选）
├── elastic                 Elasticsearch 多实例配置（至少需包含 default）
├── kafka                   Kafka 多实例配置（至少需包含 default）
├── rabbitmq                RabbitMQ 配置（url / appid）
└── client                  HTTP 客户端服务配置（供 httpclient 组件使用）
    └── <service_name>      自定义服务名称
        ├── base_uri        服务基础地址
        └── timeout         超时时间，单位秒（未设置或为 0 时默认 20）
```

## 二、API 说明

### 1. 初始化配置

```go
func NewConfig(configfilepath ...string) error
```

- `configfilepath`：可选，配置文件路径，默认为当前目录下的 `./config.json`（扩展名必须为 `.json`）。

```go
import (
	"log"

	"github.com/YaooGo/common/config"
)

if err := config.NewConfig("./config.json"); err != nil {
	log.Fatalf("load config failed: %v", err)
}
```

### 2. 读取指定配置项

```go
func Load(name string, configObj interface{}) error
```

- `name`：JSON 顶层字段名。
- `configObj`：接收反序列化结果的目标变量指针。
- 若字段不存在，返回 `config.ErrConfigNotFound`。

```go
// 示例 1：读取基础类型
var demoStr string
if err := config.Load("custom_str", &demoStr); err != nil {
	return err
}

// 示例 2：读取结构体
type CustomConfig struct {
	Name string `json:"name"`
	Ages []int  `json:"ages"`
}

var customCfg CustomConfig
if err := config.Load("custom_obj", &customCfg); err != nil {
	return err
}
```

### 3. 常用便捷方法

| 函数签名 | 说明 | 默认值 |
| :--- | :--- | :--- |
| `GetHost() string` | 获取 `host` 字段 | `"127.0.0.1"` |
| `GetPort() string` | 获取 `port` 字段 | `"8080"` |
| `GetGrpcPort() string` | 获取 `grpcport` 字段 | `"9090"` |
| `GetGinMode() string` | 根据 `debugMode` 返回 Gin 运行模式 | `"debug"`（`debugMode: false` 时返回 `"release"`） |
| `GetClintConfig(name string) (*HttpConfig, error)` | 获取 `client.<name>` 下的 HTTP 客户端配置 | `Timeout` 为 0 时默认 `20` 秒 |
| `GetALLConfig() map[string]interface{}` | 获取解析后的全部配置 map（未初始化返回 `nil`） | `nil` |

> 注：为保持向后兼容，获取 HTTP 客户端配置的函数名保留为 `GetClintConfig`。

```go
host := config.GetHost()
port := config.GetPort()
grpcPort := config.GetGrpcPort()
ginMode := config.GetGinMode()

httpCfg, err := config.GetClintConfig("service_demo")
if err != nil {
	return err
}
fmt.Println(httpCfg.BaseUri, httpCfg.Timeout)

allConfig := config.GetALLConfig()
fmt.Println(allConfig)
```

## 三、配置示例

```json
{
  "host": "127.0.0.1",
  "port": "8080",
  "debugMode": false,
  "grpcport": "9090",
  "mysql": [
    {
      "name": "default",
      "master": "root:your_password@tcp(127.0.0.1:3306)/demo?charset=utf8mb4&parseTime=True&loc=Local",
      "slaves": [
        "root:your_password@tcp(127.0.0.1:3306)/demo?charset=utf8mb4&parseTime=True&loc=Local"
      ],
      "max_idle_conns": 10,
      "max_open_conns": 32
    }
  ],
  "redis": {
    "default": {
      "default": "redis://:your_password@127.0.0.1:6379/0?dial_timeout=3s&read_timeout=3s&max_retries=2"
    }
  },
  "logfile": {
    "path": "./log",
    "name": "app",
    "maxage": 7,
    "maxsize": 500
  },
  "client": {
    "service_demo": {
      "base_uri": "http://127.0.0.1:8081",
      "timeout": 10
    },
    "service_grpc": {
      "base_uri": "127.0.0.1:50051"
    }
  },
  "custom_str": "hello",
  "custom_obj": {
    "name": "demo",
    "ages": [1, 2, 3]
  }
}
```
