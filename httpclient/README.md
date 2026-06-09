# http组件使用说明

# 一.初始化

## １.通过请求地址直接初始化

```
h, err := httpclient.NewHttpSendByHost("http://127.0.0.1:6080/api/retrieve/events/getDataList")
```

## ２.从配置文件初始化

```
h, err := httpclient.NewHttpSend("service_jinhua", "/api/retrieve/events/getDataList")
```

> 注：需要配合config组件使用
> 其中service_jinhua是配置文件中client字段下的名称，具体参考config组件（http://gitlabee.4dogs.cn/common/config）

# 二.相关请求参数设置

## 1.设置url参数（通常get请求设置参数使用）

```
var params=map[string]interface{}{
   "page":1,
   "limit":100,
}
h.GetUrlBuild(params)
```

## 2.设置SetHeader

```
var params=map[string]interface{}{
  "Authorization":"802914f9f0eb162333be54e12dddeb6b",
}
h.SetHeader(params)
```

## 3.设置body(通常post请求设置参数使用)

```
var params=map[string]interface{}{
   "page":1,
   "limit":100,
}
h.SetBody(params)
```

## 4.设置接口请求的超时时间

```
h.SetTimeout(20) //单位秒
```

## 5.设置post请求方式(form/json,默认json)

```
h.SetSendType(httpclient.SENDTYPE_FROM) //设置from表单
h.SetSendType(httpclient.SENDTYPE_JSON) //设置json
```

## 6.发送get请求

```
res, err := h.Get()
```

## 7.发送post请求

```
res, err := h.Get()
```

# 三.完整示例

## 1.get请求示例

```
uslString := "/api/v3/Policies/SecurityPolicy/id/" + policy_id
h := httpclient.NewHttpSendByHost("https://172.30.97.206" + uslString)
var params=map[string]interface{}{
    "Authorization":"Basic"
}
h.SetHeader(params)
res, err := h.Get()
```

## 2.post请求示例

```
h, err := httpclient.NewHttpSend("service_jinhua", "/api/v3/Policies/SecurityPolicy")
if err != nil {
    return nil, err
}
var params=map[string]interface{}{
   "page":1,
   "limit":100,
}
h.SetBody(params)
res, err := h.Post()
```
