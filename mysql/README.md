# mysql 组件

`github.com/YaooGo/common/mysql` 基于 [GORM v2](https://gorm.io/zh_CN/docs/index.html) 与 `gorm.io/plugin/dbresolver` 封装，支持多数据源、主从读写分离、连接池调优、上下文事务透传以及优雅关闭。

> 默认 GORM 行为：全局禁用默认事务（`SkipDefaultTransaction: true`），启用单数表名（`SingularTable: true`）。

## 一、初始化

### 1. 添加配置项

在 `config.json` 中配置 `mysql`（及可选的 `mysql_debug`），详见 [config 组件文档](../config/README.md)：

```json
{
  "mysql_debug": false,
  "mysql": [
    {
      "name": "default",
      "master": "root:your_password@tcp(127.0.0.1:3306)/demo?charset=utf8mb4&parseTime=True&loc=Local",
      "slaves": [
        "root:your_password@tcp(127.0.0.1:3306)/demo?charset=utf8mb4&parseTime=True&loc=Local"
      ],
      "max_idle_conns": 10,
      "max_open_conns": 32,
      "conn_max_idle_sec": 300,
      "conn_max_life_sec": 1800
    }
  ]
}
```

连接池参数默认值：

| 字段 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `max_idle_conns` | `10` | 最大空闲连接数（不超过 `max_open_conns`） |
| `max_open_conns` | `32` | 最大打开连接数 |
| `conn_max_idle_sec` | `300`（5 分钟） | 空闲连接最大存活时间（秒） |
| `conn_max_life_sec` | `1800`（30 分钟） | 连接最大生命周期（秒） |

### 2. 通过配置文件初始化（推荐）

在 `main` 函数中初始化（必须在 `config` 和 `logger` 初始化之后）：

```go
package main

import (
	"log"

	"github.com/YaooGo/common/config"
	"github.com/YaooGo/common/logger"
	"github.com/YaooGo/common/mysql"
)

func main() {
	if err := config.NewConfig("./config.json"); err != nil {
		log.Fatalf("init config failed: %v", err)
	}
	if err := logger.Setup(); err != nil {
		log.Fatalf("init logger failed: %v", err)
	}

	// 推荐使用 SetupWithError，避免直接 panic
	if err := mysql.SetupWithError(); err != nil {
		log.Fatalf("init mysql failed: %v", err)
	}
	defer mysql.Close()

	// 或使用兼容接口（初始化失败会 panic）：
	// mysql.Setup()
}
```

### 3. 通过 DSN 参数手动初始化

```go
// 未包含 "?" 参数时会自动拼接 ?charset=utf8mb4&parseTime=True&loc=Local
mysql.SetupByParam("root:your_password@tcp(127.0.0.1:3306)/demo")
defer mysql.Close()
```

## 二、核心功能

### 1. 获取数据库实例

```go
// 从 context 中获取（若 context 中包含事务，则优先返回事务实例；否则返回默认数据源）
db := mysql.FromContext(ctx)

// 切换到指定名称的数据源（对应配置中的 name 字段）
otherDB := mysql.FromContext(ctx, "analytics")

// 直接获取默认 *gorm.DB（并发安全）
rawDB := mysql.GetDB()

// 强制走主库读取（避免主从延迟）
masterDB := mysql.DB.UseMaster()
```

### 2. 事务使用

> 建议：事务统一在 Service 层开启与提交，避免多层嵌套产生交叉事务。

```go
func (s *StudentService) CreateStudentTx(ctx context.Context, stu *models.Student) error {
	tx := mysql.GetDB().Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer tx.Rollback() // 发生错误或 panic 时回滚，防止长事务占用连接

	// 将事务句柄写入上下文，后续 Model 层调用 mysql.FromContext(txCtx) 会自动复用该事务
	txCtx := mysql.NewContext(ctx, tx)

	if _, err := stu.AddStudent(txCtx); err != nil {
		return err
	}

	return tx.Commit().Error
}
```

### 3. 注册 GORM 插件

如需挂载自定义 `gorm.Plugin`，请在 `Setup()` / `SetupWithError()` 之前调用：

```go
mysql.RegisterPlug(myPlugin)
```

## 三、CRUD 示例

### 1. 模型定义

```go
package models

type Student struct {
	ID     int    `gorm:"primaryKey" json:"id"`
	Estate string `gorm:"column:estate" json:"estate"`
	Name   string `gorm:"column:name" json:"name"`
	Sex    int    `gorm:"column:sex" json:"sex"`
}

func (s *Student) TableName() string {
	return "student"
}
```

### 2. 查询单条数据

```go
func (s *Student) FindOne(ctx context.Context, id int) (*Student, error) {
	var student Student
	err := mysql.FromContext(ctx).Model(&Student{}).Where("id = ?", id).First(&student).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &student, nil
}
```

### 3. 分页查询多条数据

```go
func (s *Student) FindMany(ctx context.Context, name string, page, limit int) ([]Student, int64, error) {
	var (
		students []Student
		count    int64
		db       = mysql.FromContext(ctx).Model(&Student{}).Where("estate = ?", "valid")
	)
	if name != "" {
		db = db.Where("name LIKE ?", "%"+name+"%")
	}
	if err := db.Count(&count).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Limit(limit).Offset(limit * (page - 1)).Order("id DESC").Find(&students).Error; err != nil {
		return nil, 0, err
	}
	return students, count, nil
}
```

### 4. 新增数据

```go
func (s *Student) AddStudent(ctx context.Context) (int, error) {
	if err := mysql.FromContext(ctx).Create(s).Error; err != nil {
		return 0, err
	}
	return s.ID, nil
}
```

### 5. 非零值更新（忽略 `0`、`""`、`false`）

```go
func (s *Student) UpdateStudent(ctx context.Context) error {
	return mysql.FromContext(ctx).Model(&Student{}).Where("id = ?", s.ID).Updates(s).Error
}
```

### 6. 指定字段更新（包含零值）

```go
func (s *Student) ForceUpdateStudent(ctx context.Context) error {
	params := map[string]interface{}{
		"name": s.Name,
		"sex":  s.Sex,
	}
	return mysql.FromContext(ctx).Model(&Student{}).Where("id = ?", s.ID).Updates(params).Error
}
```

### 7. 物理删除

```go
func (s *Student) DelStudent(ctx context.Context) error {
	return mysql.FromContext(ctx).Unscoped().Delete(s).Error
}
```

## 四、参考资料

- [GORM 官方中文文档](https://gorm.io/zh_CN/docs/index.html)
