# server 组件

`github.com/YaooGo/common/server` 提供面向 Gin 框架的常用工具，包括请求上下文透传、统一 JSON 响应、文件流下载以及结构体字段递归拷贝。

## 一、请求上下文透传

通过 `NewContext` 与 `FromContext` 可在 Controller 层将 `*gin.Context` 包装进标准 `context.Context`，方便在 Service / Model 层按需获取请求头、上下文值等信息，降低对 Gin 的直接耦合。

### 1. 写入与读取上下文

```go
func NewContext(ctx context.Context, ginCtx *gin.Context) context.Context
func FromContext(ctx context.Context) Server
```

`Server` 接口定义如下：

```go
type Server interface {
	Header(key string) string
	GetHeaders() http.Header
	GetContext() context.Context
	Get(key string) (value interface{}, exists bool)
}
```

使用示例：

```go
// Controller 层
func GetUserHandler(c *gin.Context) {
	ctx := server.NewContext(c.Request.Context(), c)
	user, err := userService.GetUser(ctx)
	if err != nil {
		server.RespFail(c, 5000, err.Error())
		return
	}
	server.RespSuccess(c, user)
}

// Service / Model 层
func (s *UserService) GetUser(ctx context.Context) (*User, error) {
	if srv := server.FromContext(ctx); srv != nil {
		token := srv.Header("Authorization")
		_ = token
	}
	// ...
	return nil, nil
}
```

## 二、统一 HTTP 响应

### 1. 成功响应

```go
func RespSuccess(c *gin.Context, data interface{})
```

返回 HTTP `200`，JSON 格式为：

```json
{
  "code": 200,
  "msg": "",
  "data": {}
}
```

### 2. 失败响应

```go
func RespFail(c *gin.Context, code int, msg string)
```

- `code`：业务错误码（约定 `200` 表示成功，非 `200` 表示失败）。
- `msg`：错误提示信息。

返回 HTTP `200`，JSON 格式为：

```json
{
  "code": 4000,
  "msg": "参数错误",
  "data": {}
}
```

### 3. 文件下载响应

```go
func RespDownload(c *gin.Context, filename string, data []byte)
```

- `filename`：客户端下载时显示的文件名（设置 `Content-Disposition: attachment;filename=<filename>`）。
- `data`：文件二进制内容（`Content-Type: application/octet-stream`）。

使用示例：

```go
import (
	"os"

	"github.com/YaooGo/common/file"
	"github.com/YaooGo/common/server"
	"github.com/gin-gonic/gin"
)

func DownloadCSV(c *gin.Context) {
	filePath := "./test.csv"
	defer file.RemoveFile(filePath) // 如需下载后清理临时文件可保留此行

	data, err := os.ReadFile(filePath)
	if err != nil {
		server.RespFail(c, 4000, "read file failed")
		return
	}
	server.RespDownload(c, "test.csv", data)
}
```

## 三、结构体字段拷贝

```go
func BindStruct(src, dst interface{}) error
```

将源结构体 `src` 中与目标结构体 `dst` 同名且类型可赋值的导出字段（支持嵌套结构体递归拷贝）复制到 `dst` 中。

- `src`：源结构体（**值类型**，不能为指针）。
- `dst`：目标结构体（**指针类型**，且不能为 `nil`）。

使用示例：

```go
import (
	"fmt"

	"github.com/YaooGo/common/server"
)

type StudentInfo struct {
	Sex   int
	Cname string
}

type Student struct {
	Name string
	Age  int
	Info StudentInfo
}

type Teacher struct {
	Name string
	Age  int
	Info StudentInfo
}

func exampleBind() {
	student := Student{
		Name: "Alice",
		Age:  10,
		Info: StudentInfo{Sex: 1, Cname: "ClassA"},
	}
	var teacher Teacher
	if err := server.BindStruct(student, &teacher); err != nil {
		fmt.Println("bind failed:", err)
		return
	}
	fmt.Println(student, teacher)
}
```
