# elastic组件使用说明

## 一.初始化

### 1.添加配置项

> 在config.json中增加elasticsearch配置, 具体格式如下：

```
"elastic": {
    "default": ["http://192.168.0.187:9200"]
}
```

> 注：配置项目中至少有一个键值为default的配置，否则初始化会报错<br>

### 2.初始化

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

func main() {
    ...
    elastic.Setup()
    ....
}
```

> 该函数必须声明在config和log初始化之后

## 二.获取数据库实例

> func NewClient(name ...string) (\*elastic.Client, error)
> 输入参数：
> name——可选参数，实例的名称，与config中elastic字段的key值对应，不传默认取default
> 返回结果：
> elastic.Client——数据库实例
> error——错误信息

## 三.索引操作

### 1.创建一个index索引

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

func CreateIndex(ctx context.Context, indexname string) error {
    client, err := elastic.NewClient()
    if err != nil {
        return err
    }
    _, err = client.CreateIndex(indexname).Do(ctx)
    if err != nil {
        return err
    }
    return nil
}
```

### 2.检验index索引是否存在

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

func ExistsIndex(ctx context.Context, indexname string) {
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    exists, err := client.IndexExists(indexname).Do(ctx)
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Println(exists, err)
}
```

### 3.检测\_type是否存在

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

func ExistsType(ctx context.Context, indexname, typ string) {
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    exists, err := client.TypeExists().Index(indexname).Type(typ).Do(ctx)
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Println(exists)
}

```

### 4.为索引添加mapping

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

func  CreateMaping(ctx context.Context, indexname, typ string) {
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    typeMapping := `{"properties":{"taskid":{"type":"text"},"name":{"type":"text","fielddata":true},"starttime":{"type":"date"},"endtime":{"type":"date"},"status":{"type":"integer"},"count":{"type":"long"}}}`
    putresp, err := client.PutMapping().Index(indexname).Type(typ).BodyString(typeMapping).Do(context.TODO())
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Println(putresp.Acknowledged)
}

```

### 5.删除一个index索引

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

func DeleteIndex(ctx context.Context, indexname string) {
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    _, err = client.DeleteIndex(indexname).Do(ctx)
    if err != nil {
        fmt.Println(err)
        return
    }
}
```

## 四.增

### 1.json字符串形式新增一条数据

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

func AddDataByJson(ctx context.Context, index string, typ string) {
    jsonmsg := `{"taskid":"5","name":"task5","starttime":"2022/11/04 00:00:00","endtime":"2022/11/04 00:00:00","status":5,"count":5}` //json字符串
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    addRes, err := client.Index().Index(index).Type(typ).BodyJson(jsonmsg).Do(ctx)
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Println(addRes.Id, addRes.Index, addRes.Type)
}
```

### 2.struct结构体形式新增一条数据

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

type Task struct {
    TaskID    string `json:"taskid"`
    Name      string `json:"name"`
    StartTime string `json:"starttime"`
    EndTime   string `json:"endtime"`
    Status    int    `json:"status"`
    Count     int    `json:"count"`
}

func AddDataByStruct(ctx context.Context, index string, typ string) {
    task := Task{
        TaskID:    "6",
        StartTime: "2022/11/04 00:00:00",
        EndTime:   "2022/11/04 00:00:00",
        Name:      "task6",
        Status:    6,
        Count:     6,
    }
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    put1, err := client.Index().Index(index).Type(typ).BodyJson(task).Do(ctx)
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Println(put1.Id, put1.Index, put1.Type)
}
```

## 五.删

### 1.根据id删除一条数据

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

func DeleteData(ctx context.Context, index, typ, id string) {
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    _, err = client.Delete().Index(index).Type(typ).Id(id).Do(ctx)
    if err != nil {
        fmt.Println(err)
        return
    }
}
```

## 六.改

### 1.根据id修改一条数据

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

func UpdateData(ctx context.Context, index string, typ string, id string) {
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    //json字符串或结构体形式都可以
    msg := `{"taskid":"5","name":"task5","starttime":"2022/11/04 00:00:00","endtime":"2022/11/04 00:00:00","status":5,"count":5}`
    put1, err := client.Index().Index(index).Type(typ).BodyJson(msg).Id(id).Do(ctx)
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Println(put1.Id, put1.Index, put1.Type)
}
```

> 注：id不存在会新增

## 七.查

### 1.根据id查询一条数据

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

func (e *ElasticServices) FindOne(ctx context.Context, index string, typ string, id string) {
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    get1, err := client.Get().Index(index).Type(typ).Id(id).Do(ctx)
    if err != nil {
        fmt.Println(err)
        return
    }
    if get1.Found {
        fmt.Println(get1.Id, get1.Index, get1.Type, string(*get1.Source))
    }
}
```

### 2.查询所有数据

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

type Task struct {
    TaskID    string `json:"taskid"`
    Name      string `json:"name"`
    StartTime string `json:"starttime"`
    EndTime   string `json:"endtime"`
    Status    int    `json:"status"`
    Count     int    `json:"count"`
}

func (e *ElasticServices) FindAll(ctx context.Context, index string, typ string) {
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    res, err := client.Search(index).Type(typ).Do(ctx)
    var task Task
    for _, item := range res.Each(reflect.TypeOf(task)) { //从搜索结果中取数据的方法
        t := item.(Task)
        fmt.Println(t)
    }
}
```

### 3.查询总数

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

func FindCount(ctx context.Context, index string, typ string) {
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    count, err := client.Count(index).Type(typ).Do(ctx)
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Println(count)
}
```

### 4.分页查询

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

type Task struct {
    TaskID    string `json:"taskid"`
    Name      string `json:"name"`
    StartTime string `json:"starttime"`
    EndTime   string `json:"endtime"`
    Status    int    `json:"status"`
    Count     int    `json:"count"`
}

func FindAllByPage(ctx context.Context, index string, typ string, size, page int) {
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    res, err := client.Search(index).Type(typ).Size(size).From((page - 1) * size).Do(ctx)
    var task Task
    for _, item := range res.Each(reflect.TypeOf(task)) {
        if t, ok := item.(Task); ok {
            fmt.Println(t)
        }
    }
}
```

### 5.排序

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)

func FindAllBySort(ctx context.Context, index string, typ string) {
    client, err := elastic.NewClient()
    if err != nil {
        fmt.Println(err)
        return
    }
    sortQuery1 := goelastic.NewFieldSort("name") //排序字段必须设置mapping, 并且 "fielddata": true
    //sortQuery2 := goelastic.NewFieldSort("age").Desc()
    res, err := client.Search(index).SortBy(sortQuery1).Do(ctx)
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Println(res.Hits.TotalHits)
    var task Task
    for _, item := range res.Each(reflect.TypeOf(task)) { //从搜索结果中取数据的方法
        t := item.(Task)
        fmt.Println(t)
    }
}
```

> 排序字段必须设置mapping, 并且 "fielddata": true

### 6.精准查询term

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)


```

### 7.匹配查询match

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)


```

### 8.bool查询

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)


```

### 9.filter查询

```
import (
    "gitlabee.4dogs.cn/common/elastic"
)


```

### 10.常见查询场景

## 八.参考文档

> 官方文档：https://pkg.go.dev/github.com/olivere/elastic <br>
> 官方demon:https://olivere.github.io/elastic <br>
