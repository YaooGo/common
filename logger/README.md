# logger日志组件使用说明

## 一.日志初始化

### 1.通过配置文件初始化

```
err = logger.Setup()
if err != nil {
    return
}
```

> 在main函数中使用
>
> 改方法需要配合config组件使用
>
> 该方法会自动读取配置文件中的logfile字段参数并初始化，具体参考config组件（http://github.com/YaooGo/common/config）
>
> 初始化语句必须在config初始化语句之后

### 2.通过参数手动初始化

```
logger.SetupByParam("./log","log",7,500)
```

> 在main函数中使用
>
> 第一个参数表示日志文件路径
>
> 第二个参数表示日志前缀名称
>
> 第三个参数表示日志的最大保存时间（单位天）
>
> 第四个参数表示日志的最大占用空间（单位Mb）

## 二、基本使用

```
import (
    log "github.com/sirupsen/logrus"
)

func logTest() {
    log.Info("this is a loginfo test!")
    log.Error("this is a logerror test!")
    log.Panic("this is a logpanic test!")
}
```

> 注：触发error和panic方法会导致函数直接退出
