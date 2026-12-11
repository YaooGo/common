# clickhouse 组件

`github.com/YaooGo/common/clickhouse` 基于 `gorm.io/driver/clickhouse`（底层使用 `clickhouse-go/v2`）与 GORM v2 封装，支持 DSN 自动规范化、连接池配置、并发安全懒加载及优雅关闭。

## 一、初始化

### 1. 添加配置项

在 `config.json` 中增加 `clickhouse` 配置（以及可选的 `clickhouse_pool` 连接池配置）：

```json
{
  "clickhouse": "clickhouse://default:your_password@127.0.0.1:9000/default?dial_timeout=5s&max_execution_time=60",
  "clickhouse_pool": {
    "max_idle_conns": 5,
    "max_open_conns": 20,
    "conn_max_idle_sec": 120,
    "conn_max_life_sec": 600
  }
}
```

> 说明：
> - 若 `clickhouse` 字段未带 `clickhouse://` 前缀，组件会自动补全。
> - `clickhouse_pool` 为可选配置，各字段默认值如下：

| 字段 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `max_idle_conns` | `5` | 最大空闲连接数（不超过 `max_open_conns`） |
| `max_open_conns` | `20` | 最大打开连接数 |
| `conn_max_idle_sec` | `120`（2 分钟） | 空闲连接最大存活时间（秒），提前回收避免 EOF |
| `conn_max_life_sec` | `600`（10 分钟） | 连接最大生命周期（秒） |

### 2. 在入口 `main.go` 中初始化

> 注意：`clickhouse.Setup()` 必须在 `config` 和 `logger` 初始化之后调用。

```go
package main

import (
	"log"

	"github.com/YaooGo/common/clickhouse"
	"github.com/YaooGo/common/config"
	"github.com/YaooGo/common/logger"
)

func main() {
	if err := config.NewConfig("./config.json"); err != nil {
		log.Fatalf("init config failed: %v", err)
	}
	if err := logger.Setup(); err != nil {
		log.Fatalf("init logger failed: %v", err)
	}
	if _, err := clickhouse.Setup(); err != nil {
		log.Fatalf("init clickhouse failed: %v", err)
	}
	defer clickhouse.Close()
}
```

## 二、基本使用

通过 `clickhouse.NewClient()` 获取 `*gorm.DB` 实例（若尚未初始化会自动触发初始化），使用方式与 GORM 基本一致（需注意 ClickHouse SQL 语法差异）：

```go
package models

import (
	"time"

	"github.com/YaooGo/common/clickhouse"
)

type User struct {
	ID    int       `gorm:"column:id;primaryKey" json:"id"`
	Name  string    `gorm:"column:name" json:"name"`
	Sex   int       `gorm:"column:sex" json:"sex"`
	Ctime time.Time `gorm:"column:ctime" json:"ctime"`
}

func (u *User) TableName() string {
	return "user"
}

func (u *User) GetAllUserList() ([]User, error) {
	var userList []User
	db, err := clickhouse.NewClient()
	if err != nil {
		return nil, err
	}
	if err := db.Find(&userList).Error; err != nil {
		return nil, err
	}
	return userList, nil
}
```

## 三、资源释放

在服务退出前调用 `clickhouse.Close()` 优雅关闭底层连接池：

```go
if err := clickhouse.Close(); err != nil {
	log.Printf("close clickhouse failed: %v", err)
}
```
