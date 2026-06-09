# config配置组件使用说明

## 一.配置结构

> 配置文件使用json格式,结构格式如下：<br>

```
.
├──host                 web服务ip
├──port                 web服务端口
├──debugMode            gin是否开启debug模式
├──grpcport             grpc服务端口
├──mysql[]              mysql数据库相关配置（数组）
│   ├──name             配置名称
│   ├──master           主库配置
│   ├──slaves           从库配置
│   ├──max_idle_conns   最大空闲连接数
│   └──max_open_conns   最大连接数
├──redis                redis数据库相关配置
│   ├──default          主库配置
│   └──cluster          从库配置
├──logfile              日志相关配置
│   ├──path             配置文件路径地址
│   ├──name             配置文件前缀名
│   ├──maxage           日志最大保存周期（单位天）
│   └──maxsize          日志最大容量（单位Mb）
├──nsq                  nsq消息队列相关配置（废弃）
│   └──nsqd
└── client              http请求配置地址
    └──service_XXXX     http服务名称
        ├──base_uri     请求uri
        └──timeout      接口超时时间
```

## 二.功能列表

### 1.初始化配置

> func NewConfig(configfilepath ...string) error <br>
> 参数说明：<br>
> configfilepath——为配置文件路径（可选）,默认为当前文件夹的config.json文件<br>
> 使用示例如下：<br>

```
err := config.NewConfig("./config.json")
if err != nil {
    return
}
```

### 2.加载配置

> func Load(name string, configObj interface{}) error<br>
> 参数说明：<br>
> name——配置的名称<br>
> configObj——配置变量的指针<br>
> 使用示例如下：<br>

```
//示例1
var config1 string
err := config.Load("configdemon1", &config1)
if err != nil {
    return
}
//示例2
type Config2 struct {
    Name string `json:"name"`
    Age  []int  `json:"age"`
}
var config2 Config2
err = config.Load("configdemon2", &config2)
if err != nil {
    return
}
```

### 3.获取host地址

> func GetHost() string<br>
> 使用示例如下：<br>

```
host:=config.GetHost()
```

### 4.获取web服务端口号

> func GetPort() string<br>
> 使用示例如下：<br>

```
port:=config.GetPort()
```

### 5.获取grpc服务端口号

> func GetGrpcPort() string<br>
> 使用示例如下：<br>

```
grpcport:=config.GetGrpcPort()
```

### 6.获取gin框架debug模式

> func GetGinMode() string<br>
> 使用示例如下：<br>

```
gindebug:=config.GetGinMode()
```

### 6.获取http客户端的相关配置

> func GetClintConfig(name string) (\*HttpConfig, error)<br>
> 参数说明：<br>
> name——http客户端名称<br>
> 使用示例如下：<br>

```
gindebug:=config.GetClintConfig("service_jinhua")
```

### 7.获取所有配置信息

> func GetALLConfig() map[string]interface{}<br>
> 使用示例如下：<br>

```
allConfig:=config.GetALLConfig()
fmt.print(allConfig)
```

## 三.配置示例

```
{
  "host": "127.0.0.1",
  "port": "8080",
  "debugMode": false,
  "grpcport": "9090",
  "mysql": [
    {
      "name": "default",
      "master":"root:123456@tcp(127.0.0.1:3306)/smartdefense?charset=utf8mb4&parseTime=True&loc=Local",
      "slaves":["root:123456@tcp(127.0.0.1:3306)/smartdefense?charset=utf8mb4&parseTime=True&loc=Local"]
    }
  ],
  "redis": {
    "default": "redis://:CM$ecThreat%232015@192.168.0.187:6379/0?dial_timeout=3&read_timeout=6s&max_retries=2",
    "cluster": ["redis://:CM$ecThreat%232015@192.168.0.187:6379/0?dial_timeout=3&read_timeout=6s&max_retries=2"]
  },
  "logfile": {
    "path": "../../log",
    "name": "log",
    "maxage": 7,
    "maxsize":500
  },
  "nsq": {
    "nsqd": ["http://127.0.0.1:4151"]
  },
  "client": {
    "service_jinhua": {
      "base_uri": "http://127.0.0.1:8081",
      "timeout": 10
    },
    "service_grpc": {
      "base_uri": "127.0.0.1:50051"
    }
  },
  "configdemon1": "demon1",  //自定义配置1
  "configdemon2": {          //自定义配置1
    "name": "namedemon2",
    "age": [1,2,3]
  }
}
```
