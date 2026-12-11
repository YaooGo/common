# httpclient 组件

`github.com/YaooGo/common/httpclient` 封装了基于标准库 `net/http` 的 HTTP 请求客户端，内置共享连接池（`MaxIdleConns: 100`、`MaxIdleConnsPerHost: 20`、`IdleConnTimeout: 90s`），支持直接传入完整 URL 或配合 `config` 组件按服务名初始化，支持 `GET`、`POST`、`PUT` 请求及 JSON / Form 编码。

> 注意：内置 `http.Transport` 默认跳过 HTTPS 证书校验（`InsecureSkipVerify: true`），适用于内网服务调用场景。

## 一、初始化

### 1. 通过完整请求地址直接初始化

```go
func NewHttpSendByHost(link string) *HttpSend
```

```go
h := httpclient.NewHttpSendByHost("http://127.0.0.1:6080/api/events/list")
```

> 默认超时时间为 `20` 秒，默认请求体类型为 `httpclient.SENDTYPE_JSON`。

### 2. 通过配置文件中的服务名初始化

```go
func NewHttpSend(serverName string, uri string) (*HttpSend, error)
```

需先初始化 `config` 组件，并在 `config.json` 的 `client` 字段下配置对应服务（详见 [config 组件文档](../config/README.md)）：

```json
{
  "client": {
    "service_demo": {
      "base_uri": "http://127.0.0.1:8081",
      "timeout": 10
    }
  }
}
```

```go
h, err := httpclient.NewHttpSend("service_demo", "/api/events/list")
if err != nil {
	return err
}
```

## 二、请求配置与发送

### 1. 拼接 URL 查询参数（通常用于 GET 请求）

支持基础标量类型及切片（`[]int`、`[]int64`、`[]float64`、`[]string`、`[]interface{}`）：

```go
params := map[string]interface{}{
	"page":  1,
	"limit": 100,
}
h.GetUrlBuild(params)
```

### 2. 设置请求头

```go
headers := map[string]interface{}{
	"Authorization": "Bearer your_token",
}
h.SetHeader(headers)
```

### 3. 设置请求体（用于 POST / PUT 请求）

```go
body := map[string]interface{}{
	"page":  1,
	"limit": 100,
}
h.SetBody(body)
```

### 4. 设置超时时间（单位：秒）

```go
h.SetTimeout(20)
```

### 5. 设置请求体编码格式（默认 JSON）

```go
h.SetSendType(httpclient.SENDTYPE_JSON) // application/json; charset=utf-8（默认）
h.SetSendType(httpclient.SENDTYPE_FROM) // application/x-www-form-urlencoded
```

> 注：为保持向后兼容，表单模式常量名保留为 `SENDTYPE_FROM`。

### 6. 发送请求

| 方法 | 说明 |
| :--- | :--- |
| `Get() ([]byte, error)` | 发送 `GET` 请求并返回响应体（非 `2xx` 状态码会返回 error） |
| `Post() ([]byte, error)` | 发送 `POST` 请求并返回响应体（非 `2xx` 状态码会返回 error） |
| `Put() ([]byte, error)` | 发送 `PUT` 请求并返回响应体（非 `2xx` 状态码会返回 error） |
| `Send(method string) (*http.Response, error)` | 底层方法，发送任意 HTTP 方法请求并返回原始 `*http.Response`（调用方需负责关闭 `resp.Body`） |
| `GetBody(resp *http.Response) ([]byte, error)` | 读取并关闭响应体，非 `2xx` 状态码返回 error |
| `GetHeader(resp *http.Response) map[string]string` | 提取响应头（每个 key 取首个值） |

```go
// GET 请求
res, err := h.Get()

// POST 请求
res, err := h.Post()

// PUT 请求
res, err := h.Put()
```

## 三、完整示例

### 1. GET 请求示例

```go
package main

import (
	"fmt"

	"github.com/YaooGo/common/httpclient"
)

func getPolicy(policyID string) ([]byte, error) {
	urlPath := "/api/v3/Policies/SecurityPolicy/id/" + policyID
	h := httpclient.NewHttpSendByHost("https://127.0.0.1" + urlPath)
	h.SetHeader(map[string]interface{}{
		"Authorization": "Basic your_credentials",
	})
	h.SetTimeout(10)

	res, err := h.Get()
	if err != nil {
		return nil, err
	}
	fmt.Println(string(res))
	return res, nil
}
```

### 2. POST 请求示例

```go
func createPolicy() ([]byte, error) {
	h, err := httpclient.NewHttpSend("service_demo", "/api/v3/Policies/SecurityPolicy")
	if err != nil {
		return nil, err
	}
	h.SetBody(map[string]interface{}{
		"page":  1,
		"limit": 100,
	})
	return h.Post()
}
```
