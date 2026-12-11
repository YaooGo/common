# redis 组件

`github.com/YaooGo/common/redis` 基于 [go-redis/v8](https://github.com/go-redis/redis) 封装，支持多实例管理、单机与集群模式、默认超时/连接池参数兜底、启动探测告警及优雅关闭。

## 一、初始化

### 1. 添加配置项

在 `config.json` 中添加 `redis` 配置项（详见 [config 组件文档](../config/README.md)）：

```json
{
  "redis": {
    "default": {
      "default": "redis://:your_password@127.0.0.1:6379/0?dial_timeout=3s&read_timeout=3s&max_retries=2"
    },
    "cluster_demo": {
      "cluster": [
        "127.0.0.1:7001",
        "127.0.0.1:7002",
        "127.0.0.1:7003"
      ],
      "password": "your_password"
    }
  }
}
```

> 配置说明：
> - 顶层 `redis` 对象中**必须**包含键名为 `default` 的配置项，否则初始化会返回错误。
> - 每个实例配置支持 `default`（单机模式 URL）和 `cluster`（集群模式节点列表，支持 `host:port` 或 `redis://...` URL）及可选的 `password` 字段；若 `default` 非空，则优先按单机模式初始化。
> - 若 URL 中的用户名或密码包含特殊字符（如 `#`、`%`、`&`、`+`、`=`、`?` 等），需进行 URL 编码（例如 `#` 替换为 `%23`）。
> - 未显式指定参数时的默认兜底值：`DialTimeout=3s`、`ReadTimeout=3s`、`WriteTimeout=3s`、`PoolTimeout=4s`、`IdleTimeout=3m`、`MaxRetries=2`、`MinIdleConns=5`。

### 2. 通过配置文件初始化（推荐）

在 `main` 函数中初始化（必须在 `config` 和 `logger` 初始化之后）：

```go
package main

import (
	"log"

	"github.com/YaooGo/common/config"
	"github.com/YaooGo/common/logger"
	"github.com/YaooGo/common/redis"
)

func main() {
	if err := config.NewConfig("./config.json"); err != nil {
		log.Fatalf("init config failed: %v", err)
	}
	if err := logger.Setup(); err != nil {
		log.Fatalf("init logger failed: %v", err)
	}

	// 推荐使用 SetupWithError，避免直接 panic
	if err := redis.SetupWithError(); err != nil {
		log.Fatalf("init redis failed: %v", err)
	}
	defer redis.Close()

	// 或使用兼容接口（初始化失败会 panic）：
	// redis.Setup()
}
```

### 3. 通过参数手动初始化

```go
func SetupByParam(params []string, setType ...string)
```

- `params`：必选，连接地址列表（至少包含一个元素）。
- `setType`：可选，`"default"`（单机模式，默认）或 `"cluster"`（集群模式）。初始化后注册到名为 `"default"` 的实例。

```go
// 单机模式
redis.SetupByParam(
	[]string{"redis://:your_password@127.0.0.1:6379/0?dial_timeout=3s&read_timeout=3s&max_retries=2"},
	"default",
)
defer redis.Close()

// 集群模式
redis.SetupByParam(
	[]string{"127.0.0.1:7001", "127.0.0.1:7002", "127.0.0.1:7003"},
	"cluster",
)
defer redis.Close()
```

## 二、获取客户端实例

### 1. 获取单机实例

```go
func NewClient(name ...string) (*RdsClient, error)
```

- `name`：可选，对应 `config.json` 中 `redis` 下的实例名，不传默认取 `"default"`。
- 返回 `*RdsClient`（内嵌 `*goredis.Client`）和错误信息。

### 2. 获取集群实例

```go
func NewCluster(name ...string) (*RdsCluster, error)
```

- `name`：可选，对应 `config.json` 中 `redis` 下的实例名，不传默认取 `"default"`。
- 返回 `*RdsCluster`（内嵌 `*goredis.ClusterClient`）和错误信息。

## 三、使用示例

### 1. String 读写

```go
package cache

import (
	"context"
	"time"

	"github.com/YaooGo/common/redis"
)

type CacheRepo struct{}

// 写入默认实例
func (r *CacheRepo) SetString(ctx context.Context, key, value string, expireSeconds int) error {
	cli, err := redis.NewClient()
	if err != nil {
		return err
	}
	return cli.Set(ctx, key, value, time.Duration(expireSeconds)*time.Second).Err()
}

// 写入指定命名实例
func (r *CacheRepo) SetStringToNamed(ctx context.Context, instance, key, value string, expireSeconds int) error {
	cli, err := redis.NewClient(instance)
	if err != nil {
		return err
	}
	return cli.Set(ctx, key, value, time.Duration(expireSeconds)*time.Second).Err()
}

// 读取 String
func (r *CacheRepo) GetString(ctx context.Context, key string) (string, error) {
	cli, err := redis.NewClient()
	if err != nil {
		return "", err
	}
	return cli.Get(ctx, key).Result()
}
```

### 2. List 常用操作

```go
// 向列表末尾插入单个或多个元素
func (r *CacheRepo) RPush(ctx context.Context, key string, values ...interface{}) error {
	cli, err := redis.NewClient()
	if err != nil {
		return err
	}
	return cli.RPush(ctx, key, values...).Err()
}

// 向列表头部插入元素
func (r *CacheRepo) LPush(ctx context.Context, key string, values ...interface{}) error {
	cli, err := redis.NewClient()
	if err != nil {
		return err
	}
	return cli.LPush(ctx, key, values...).Err()
}

// 获取列表所有元素
func (r *CacheRepo) LRangeAll(ctx context.Context, key string) ([]string, error) {
	cli, err := redis.NewClient()
	if err != nil {
		return nil, err
	}
	return cli.LRange(ctx, key, 0, -1).Result()
}

// 获取列表长度
func (r *CacheRepo) LLen(ctx context.Context, key string) (int64, error) {
	cli, err := redis.NewClient()
	if err != nil {
		return 0, err
	}
	return cli.LLen(ctx, key).Result()
}

// 删除列表中等于 value 的元素（count=0 删除全部，count>0 从头部删 count 个，count<0 从尾部删）
func (r *CacheRepo) LRem(ctx context.Context, key string, count int64, value interface{}) error {
	cli, err := redis.NewClient()
	if err != nil {
		return err
	}
	return cli.LRem(ctx, key, count, value).Err()
}
```

### 3. 删除 Key

```go
func (r *CacheRepo) DelKey(ctx context.Context, keys ...string) error {
	cli, err := redis.NewClient()
	if err != nil {
		return err
	}
	return cli.Del(ctx, keys...).Err()
}
```
