# clickhouse组件使用说明

## 一、初始化

### 1、修改配置文件

> 在config.json中增加elasticsearch配置, 具体格式如下：

```
"clickhouse":"default:CM$ecThreat%232015@192.168.0.187:9000,192.168.0.189:9000/flowanalysis?dial_timeout=5s&max_execution_time=60",
```

### 2、在入口main.go文件中增加初始化函数

```
import (
    "github.com/YaooGo/common/clickhouse"
)

func main() {
    ...
    clickhouse.Setup()
    ....
}
```

> 该函数必须声明在config和log初始化之后

## 二、基本使用

> 使用基本同GORM(个别语法不同)

```
package models

import (
	"github.com/YaooGo/common/clickhouse"
	"time"
)

type User struct {
    ID    int       `gorm:"column:id;primary_key" json:"id"`
    Name  string    `gorm:"column:name" json:"name"`
    Sex   int       `gorm:"column:sex" json:"sex"`
    Ctime time.Time `gorm:"column:ctime" json:"ctime"`
}

func (u *User) TableName() string {
	return "user"
}

func (u *User) GetAllUserList() ([]User, error) {
    var userList []User
    db, err := clickhouse.NewClient()
    if err != nil {
        return nil, err
    }
    db.Find(&userList)
    return userList, nil
}



```
