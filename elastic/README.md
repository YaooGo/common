# elastic 组件

`github.com/YaooGo/common/elastic` 基于 [olivere/elastic](https://github.com/olivere/elastic) v6 封装（适用于 Elasticsearch 6.x），提供多实例配置管理与客户端获取能力。

## 一、初始化

### 1. 添加配置项

在 `config.json` 中增加 `elastic` 配置（详见 [config 组件文档](../config/README.md)）：

```json
{
  "elastic": {
    "default": [
      "http://127.0.0.1:9200"
    ]
  }
}
```

> 注：配置中**至少需要包含**键名为 `default` 的实例，否则 `Setup()` 会触发 panic。每个实例对应一个地址列表，初始化时会按顺序尝试连接，首个连接成功的节点将被用于创建客户端。

### 2. 初始化

在 `main.go` 中调用 `elastic.Setup()`（必须在 `config` 和 `logger` 初始化之后）：

```go
package main

import (
	"log"

	"github.com/YaooGo/common/config"
	"github.com/YaooGo/common/elastic"
	"github.com/YaooGo/common/logger"
)

func main() {
	if err := config.NewConfig("./config.json"); err != nil {
		log.Fatalf("init config failed: %v", err)
	}
	if err := logger.Setup(); err != nil {
		log.Fatalf("init logger failed: %v", err)
	}
	elastic.Setup()
}
```

## 二、获取客户端实例

```go
func NewClient(name ...string) (*olivere.Client, error)
```

- `name`：可选，对应 `config.json` 中 `elastic` 字段下的实例名，不传默认取 `"default"`。
- 返回 `*github.com/olivere/elastic.Client` 实例与错误信息。

如需直接连接单个地址而不依赖配置文件，也可使用：

```go
func Connect(ip string) (*Elastic, error)
```

## 三、索引操作

```go
import (
	"context"
	"fmt"

	"github.com/YaooGo/common/elastic"
)

// 1. 创建索引
func CreateIndex(ctx context.Context, indexName string) error {
	client, err := elastic.NewClient()
	if err != nil {
		return err
	}
	_, err = client.CreateIndex(indexName).Do(ctx)
	return err
}

// 2. 检查索引是否存在
func ExistsIndex(ctx context.Context, indexName string) (bool, error) {
	client, err := elastic.NewClient()
	if err != nil {
		return false, err
	}
	return client.IndexExists(indexName).Do(ctx)
}

// 3. 检查 _type 是否存在
func ExistsType(ctx context.Context, indexName, typ string) (bool, error) {
	client, err := elastic.NewClient()
	if err != nil {
		return false, err
	}
	return client.TypeExists().Index(indexName).Type(typ).Do(ctx)
}

// 4. 为索引设置 Mapping
func CreateMapping(ctx context.Context, indexName, typ string) error {
	client, err := elastic.NewClient()
	if err != nil {
		return err
	}
	typeMapping := `{
		"properties": {
			"taskid":    {"type": "keyword"},
			"name":      {"type": "text", "fielddata": true},
			"starttime": {"type": "date"},
			"endtime":   {"type": "date"},
			"status":    {"type": "integer"},
			"count":     {"type": "long"}
		}
	}`
	resp, err := client.PutMapping().Index(indexName).Type(typ).BodyString(typeMapping).Do(ctx)
	if err != nil {
		return err
	}
	fmt.Println("mapping acknowledged:", resp.Acknowledged)
	return nil
}

// 5. 删除索引
func DeleteIndex(ctx context.Context, indexName string) error {
	client, err := elastic.NewClient()
	if err != nil {
		return err
	}
	_, err = client.DeleteIndex(indexName).Do(ctx)
	return err
}
```

## 四、文档增删改

```go
type Task struct {
	TaskID    string `json:"taskid"`
	Name      string `json:"name"`
	StartTime string `json:"starttime"`
	EndTime   string `json:"endtime"`
	Status    int    `json:"status"`
	Count     int    `json:"count"`
}

// 1. JSON 字符串新增文档
func AddDataByJSON(ctx context.Context, index, typ string) error {
	client, err := elastic.NewClient()
	if err != nil {
		return err
	}
	jsonMsg := `{"taskid":"5","name":"task5","starttime":"2026-01-01T00:00:00Z","endtime":"2026-01-01T01:00:00Z","status":5,"count":5}`
	res, err := client.Index().Index(index).Type(typ).BodyString(jsonMsg).Do(ctx)
	if err != nil {
		return err
	}
	fmt.Println(res.Id, res.Index, res.Type)
	return nil
}

// 2. 结构体新增文档
func AddDataByStruct(ctx context.Context, index, typ string, task Task) error {
	client, err := elastic.NewClient()
	if err != nil {
		return err
	}
	res, err := client.Index().Index(index).Type(typ).BodyJson(task).Do(ctx)
	if err != nil {
		return err
	}
	fmt.Println(res.Id, res.Index, res.Type)
	return nil
}

// 3. 根据 ID 覆盖更新文档（若 ID 不存在则会新增）
func UpdateData(ctx context.Context, index, typ, id string, task Task) error {
	client, err := elastic.NewClient()
	if err != nil {
		return err
	}
	res, err := client.Index().Index(index).Type(typ).Id(id).BodyJson(task).Do(ctx)
	if err != nil {
		return err
	}
	fmt.Println(res.Id, res.Index, res.Type)
	return nil
}

// 4. 根据 ID 删除文档
func DeleteData(ctx context.Context, index, typ, id string) error {
	client, err := elastic.NewClient()
	if err != nil {
		return err
	}
	_, err = client.Delete().Index(index).Type(typ).Id(id).Do(ctx)
	return err
}
```

## 五、文档查询

构造查询条件时，需要引入底层包（建议使用别名 `olivere` 避免与当前包名冲突）：

```go
import (
	"context"
	"fmt"
	"reflect"

	"github.com/YaooGo/common/elastic"
	olivere "github.com/olivere/elastic"
)
```

### 1. 根据 ID 查询单条数据

```go
func FindOne(ctx context.Context, index, typ, id string) error {
	client, err := elastic.NewClient()
	if err != nil {
		return err
	}
	res, err := client.Get().Index(index).Type(typ).Id(id).Do(ctx)
	if err != nil {
		return err
	}
	if res.Found && res.Source != nil {
		fmt.Println(res.Id, res.Index, res.Type, string(*res.Source))
	}
	return nil
}
```

### 2. 分页查询与总数统计

```go
func FindByPage(ctx context.Context, index, typ string, page, size int) ([]Task, int64, error) {
	client, err := elastic.NewClient()
	if err != nil {
		return nil, 0, err
	}
	res, err := client.Search(index).
		Type(typ).
		From((page - 1) * size).
		Size(size).
		Do(ctx)
	if err != nil {
		return nil, 0, err
	}

	tasks := make([]Task, 0, len(res.Hits.Hits))
	var t Task
	for _, item := range res.Each(reflect.TypeOf(t)) {
		if task, ok := item.(Task); ok {
			tasks = append(tasks, task)
		}
	}
	return tasks, res.TotalHits(), nil
}

func FindCount(ctx context.Context, index, typ string) (int64, error) {
	client, err := elastic.NewClient()
	if err != nil {
		return 0, err
	}
	return client.Count(index).Type(typ).Do(ctx)
}
```

### 3. 排序查询

> 注：若对 `text` 类型字段排序，Mapping 中需设置 `"fielddata": true`，或改用 `keyword` 类型字段。

```go
func FindAllBySort(ctx context.Context, index, typ string) error {
	client, err := elastic.NewClient()
	if err != nil {
		return err
	}
	sortField := olivere.NewFieldSort("name").Asc()
	res, err := client.Search(index).Type(typ).SortBy(sortField).Do(ctx)
	if err != nil {
		return err
	}
	var t Task
	for _, item := range res.Each(reflect.TypeOf(t)) {
		fmt.Println(item.(Task))
	}
	return nil
}
```

### 4. 常用条件查询（Term / Match / Bool / Filter）

```go
func SearchWithQueries(ctx context.Context, index, typ string) error {
	client, err := elastic.NewClient()
	if err != nil {
		return err
	}

	// 1. 精确查询（term）
	termQuery := olivere.NewTermQuery("taskid", "5")

	// 2. 分词匹配查询（match）
	matchQuery := olivere.NewMatchQuery("name", "task5")

	// 3. 布尔组合查询（bool + filter）
	boolQuery := olivere.NewBoolQuery().
		Must(matchQuery).
		Filter(
			termQuery,
			olivere.NewRangeQuery("status").Gte(1).Lte(10),
		)

	res, err := client.Search(index).Type(typ).Query(boolQuery).Do(ctx)
	if err != nil {
		return err
	}
	fmt.Println("total hits:", res.TotalHits())
	return nil
}
```

## 六、参考文档

- [olivere/elastic GoDoc](https://pkg.go.dev/github.com/olivere/elastic)
- [olivere/elastic 官方文档与示例](https://olivere.github.io/elastic)
