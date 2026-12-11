# logger 日志组件

`github.com/YaooGo/common/logger` 基于 [logrus](https://github.com/sirupsen/logrus) 和 [file-rotatelogs](https://github.com/lestrrat-go/file-rotatelogs) 封装，默认输出 JSON 格式日志，支持按天（24 小时）和按单文件体积自动切割，并自动清理过期日志文件。

## 一、初始化

### 1. 通过配置文件初始化（推荐）

先在 `config.json` 中配置 `logfile` 字段（详见 [config 组件文档](../config/README.md)）：

```json
{
  "logfile": {
    "path": "./log",
    "name": "app",
    "maxage": 14,
    "maxsize": 500
  }
}
```

| 字段 | 类型 | 默认值 | 说明 |
| :--- | :--- | :--- | :--- |
| `path` | `string` | `"./log"` | 日志文件存放目录 |
| `name` | `string` | `"log"` | 日志文件名前缀，实际生成 `{name}.YYYYMMDD.log`，并在同目录创建指向最新日志的软链 `{name}` |
| `maxage` | `int` | `14` | 日志最大保留天数，超期自动删除 |
| `maxsize` | `int64` | `500` | 单个日志文件最大体积（单位：MB） |

在 `main` 函数中调用 `logger.Setup()`：

```go
package main

import (
	"log"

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
}
```

> 注意：`logger.Setup()` 依赖 `config` 组件，必须在 `config.NewConfig(...)` 之后调用。

### 2. 通过参数手动初始化

若不依赖 `config` 组件，可直接传入参数初始化：

```go
func SetupByParam(paths, name string, maxage int, maxsize int64)
```

- `paths`：日志文件存放目录
- `name`：日志文件名前缀
- `maxage`：日志最大保留时间（单位：天）
- `maxsize`：单个日志文件最大体积（单位：MB）

```go
logger.SetupByParam("./log", "app", 7, 500)
```

## 二、基本使用

初始化完成后，直接使用 `github.com/sirupsen/logrus` 打印日志即可，日志会自动按 JSON 格式写入配置的文件中：

```go
import (
	log "github.com/sirupsen/logrus"
)

func logExample() {
	log.Info("this is an info log")
	log.Warnf("user %s login warning", "alice")
	log.Error("this is an error log")
	// log.Panic("critical error") // 会触发 panic
}
```

> 提示：
> - `log.Error` 仅记录 Error 级别日志，**不会**导致函数或进程退出。
> - `log.Panic` 会在记录日志后触发 `panic`；`log.Fatal` 会在记录日志后调用 `os.Exit(1)` 终止进程，请谨慎使用。
