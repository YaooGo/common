# server组件使用方法

## 一.功能列表

### 1.根据gin上下文生成一个新的上下文（通常用在控制层）

> func NewContext(ctx context.Context, ginCtx \*gin.Context) context.Context<br>
> 参数说明：<br>
> ctx——上下文<br>
> ginCtx——gin上下文<br>

### 2.从上下文中获取相关server(通常用在models层)

> func FromContext(ctx context.Context) Server<br>
> 参数说明：<br>
> ctx——上下文<br>

### 3.http请求返回成功

> func RespSuccess(c \*gin.Context, data interface{})<br>
> 参数说明：<br>
> c——gin上下文<br>
> data——返回的数据<br>

### 4.http请求返回失败

> func RespFail(c \*gin.Context, code int, msg string)<br>
> 参数说明：<br>
> c——gin上下文<br>
> code——接口请求的错误码,200成功，非200失败<br>
> msg——错误信息说明<br>

### 5.表单下载文件的形式返回

#### 函数说明

> func RespDownload(c \*gin.Context, filename string, data []byte)<br>
> 输入参数：<br>
> c——gin上下文<br>
> filename——下载后文件显示的文件名<br>
> data——文件数据流<br>

#### 使用示例

```
import (
    "github.com/YaooGo/common/server"
    "github.com/YaooGo/common/file"
)
filepath := "./test.csv"
defer file.RemoveFile(filepath) //请求完自动删除该文件，不需要删除可以不加
data, err:= ioutil.ReadFile(filepath)
if err!=nil{
    server.RespFail(c, 4000, "read file fail!")
}
server.RespDownload(c, "test.csv", data)
```

### 5.将一个结构体的值赋给另一个结构体

> func BindStruct(src, dst interface{}) error<br>
> 输入参数：<br>
> src——源结构体，值类型<br>
> dst——目的结构体，引用类型<br>

#### 使用示例

```
import (
    "github.com/YaooGo/common/server"
)

var student = Student{
    Name: "XIAOZHI",
    Age:  10,
    Info: struct {
        Sex   int
        Cname string
    }{Sex: 1, Cname: "hao"},
}
var teacher Teacher
server.BindStruct(student, &teacher)
fmt.Println(student, teacher)
```
