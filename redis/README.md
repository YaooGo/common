# redis组件使用说明

> 注意：目前该组件仅支持redis-v6版本<br>

## 一.初始化

### 1.添加配置项

> 在config.json中添加配置项，配置格式如下：<br>

```
"redis": {
    "default": {
        "default": "redis://:CM$ecThreat%232015@192.168.0.187:6379/0?dial_timeout=3&read_timeout=6s&max_retries=2",
        "cluster": ["redis://:CM$ecThreat%232015@192.168.0.187:6379/0?dial_timeout=3&read_timeout=6s&max_retries=2"]
    },
    "local": {
        "default": "redis://:@127.0.0.1:6379/0?dial_timeout=3&read_timeout=6s&max_retries=2",
        "cluster": ["redis://:@127.0.0.1:6379/0?dial_timeout=3&read_timeout=6s&max_retries=2"]
    }
}
```

> 配置项目中至少有一个键值为default的配置，否则初始化会报错<br>
> 单个配置项中default字段表示单机部署的redis，cluster表示集群redis，两个配置项至少有一个，如果两个都有，优先使用default配置；

### 2.通过配置文件初始化

> 在main函数中添加初始化语句

```
import 	"gitlabee.4dogs.cn/common/redis"

func main() {
    ......
    redis.Setup()
    ......
}
```

> 初始化语句必须在log和config初始化语句之后

### 3.通过参数手动初始化

> func SetupByParam(params []string, setType ...string)<br>
> 输入参数：<br>
> params——必选参数，初始化参数，至少有一个元素；<br>
> setType——可选参数，初始化类型，default（单例模式，默认）或cluster（集权模式）；<br>
>
> 使用示例如下：

```
import 	"gitlabee.4dogs.cn/common/redis"
func main() {
    ......
    redis.SetupByParam([]string{"redis://:@127.0.0.1:6379/0?dial_timeout=3&read_timeout=6s&max_retries=2"},"default")
    ......
}

```

> 在main函数中使用
>
> 初始化语句必须在log和config初始化语句之后
>
> 如果账号或密码中含有特殊字符，如#、%、&、+、=、?等，需要url编码，如#替换为%23

## 三.获取数据库实例

### 1.获取单例实例

> func NewClient(name ...string) (\*RdsClient, error)<br>
> 输入参数：<br>
> name——可选参数，实例的名称，与config中redis字段的key值对应，不传默认取default<br>
> 返回结果：<br>
> RdsClient——redis数据库实例<br>
> error——错误信息<br>

### 2.获取集群实例

> func NewCluster(name ...string) (\*RdsCluster, error)<br>
> 输入参数：<br>
> name——可选参数，实例的名称，与config中redis字段的key值对应，不传默认取default<br>
> 返回结果：<br>
> RdsClient——redis数据库实例<br>
> error——错误信息<br>

## 四.使用示例

### 1.新增string类型

```
import 	"gitlabee.4dogs.cn/common/redis"

type Redis struct{}
//向default（默认）数据库实例中新增数据
func (r *Redis) SetString1(ctx context.Context, key string, value string, expirattime int) error {
	rediscli, err := redis.NewClient()
	if err != nil {
		return err
	}
	err = rediscli.Set(ctx, key, value, time.Duration(expirattime)*time.Second).Err()
	return err
}
//向local数据库实例中新增数据
func (r *Redis) SetString2(ctx context.Context, key string, value string, expirattime int) error {
	rediscli, err := redis.NewClient("local")
	if err != nil {
		return err
	}
	err = rediscli.Set(ctx, key, value, time.Duration(expirattime)*time.Second).Err()
	return err
}
```

### 2.查询string

```
func (r *Redis) Get(ctx context.Context, key string) (string, error) {
	rediscli, err := redis.NewClient()
	if err != nil {
		return "", err
	}
	getRedisString := rediscli.Get(ctx, key)
	if err := getRedisString.Err(); err != nil {
		return "", err
	}
	return getRedisString.Val(), nil
}
```

### 3.向链表的末尾插入一个元素

```
func (r *Redis) SetListRPush(ctx context.Context, key string, value interface{}) error {
	rediscli, err := redis.NewClient()
	if err != nil {
		return err
	}
	if err := rediscli.RPush(ctx, key, value).Err(); err != nil {
		return err
	}
	return nil
}
```

### 4.向链表的末尾插入多个元素

```
func (r *Redis) SetListRPushAll(ctx context.Context, key string, value ...interface{}) error {
	rediscli, err := redis.NewClient()
	if err != nil {
		return err
	}
	if err := rediscli.RPush(ctx, key, value...).Err(); err != nil {
		return err
	}
	return nil
}
```

### 5.向链表的首位插入一个元素

```
func (r *Redis) SetListLPush(ctx context.Context, key string, value interface{}) error {
	rediscli, err := redis.NewClient()
	if err != nil {
		return err
	}
	if err := rediscli.LPush(ctx, key, value).Err(); err != nil {
		return err
	}
	return nil
}
```

### 6.取出链表中的所有元素

```
func (r *Redis) GetListLRange(ctx context.Context, key string, auditWaitList *[]string) error {
	rediscli, err := redis.NewClient()
	if err != nil {
		return err
	}
	data := rediscli.LRange(ctx, key, 0, -1)
	if data == nil {
		return nil
	}
	*auditWaitList = data.Val()
	return nil
}
```

### 7.获取链表长度

```
func (r *Redis) GetListLen(ctx context.Context, key string) (int64, error) {
	rediscli, err := redis.NewClient()
	if err != nil {
		return 0, err
	}
	getKeyLong := rediscli.LLen(ctx, key)
	if err := getKeyLong.Err(); err != nil {
		return 0, err
	}
	return getKeyLong.Val(), nil
}
```

### 8.删除链表中所有等于value的元素

```
func (r *Redis) DeleteListLRem(ctx context.Context, key string, value interface{}) error {
	rediscli, err := redis.NewClient()
	if err != nil {
		return err
	}
	if err := rediscli.LRem(ctx, key, 0, value).Err(); err != nil {
		return err
	}
	return nil
}
```

### 9.删除链表中等于value的元素，并指定删除的个数

```
func (r *Redis) ListLRem(ctx context.Context, key string, nums int, value interface{}) error {
	rediscli, err := redis.NewClient()
	if err != nil {
		return err
	}
	if err := rediscli.LRem(ctx, key, int64(nums), value).Err(); err == nil {
		return nil
	}
	return nil
}
```

### 10.删除某个链表

```
func (r *Redis) DelKey(ctx context.Context, key string) error {
	rediscli, err := redis.NewClient()
	if err != nil {
		return err
	}
	if err := rediscli.Del(ctx, key).Err(); err == nil {
		return nil
	}
	return nil
}
```
