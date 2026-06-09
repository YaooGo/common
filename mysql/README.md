# mysql组件使用说明

## 一.数据初始化

### 1.通过配置文件初始化

```
mysql.Setup()
```

> 在main函数中使用
>
> 改方法需要配合config组件使用
>
> 该方法会自动读取配置文件中的mysql字段参数并初始化，具体参考config组件（http://gitlabee.4dogs.cn/common/config）
>
> 初始化语句必须在log和config初始化语句之后

### 2.通过参数手动初始化

```
mysql.SetupByParam("root:123456@tcp(192.168.0.190:3306)/smartdefense")
```

> 在main函数中使用
>
> 初始化语句必须在log和config初始化语句之后

## 二.基本功能介绍

### 1.从ctx中获取数据库实例

```
db = mysql.FromContext(ctx) //使用默认default数据库
```

### 2.切换数据库实例

```
db = mysql.FromContext(ctx, "jinhua")  //切换jinhua数据库，不建议使用
```

### 3.事务使用

> 注：事务只允许使用在service层中，以防止交叉事务的出现

```
//  启动一个事务 session
tx := mysql.DB.Begin()
// 设置事务上下文
dCtx := mysql.NewContext(ctx, tx)
defer tx.Rollback() //必须写，否则会长时间占用数据库线程

//调用model层函数
var studentres  models.Student
_, err := studentres.AddStudent(dCtx)

.......

//提交事务
if err := tx.Commit().Error; err != nil {
    return err
}
```

## 三、完整示例

### 1.数据结构定义

```
type Student struct {
	ID     int    `gorm:"primarykey" json:"id"`
	Estate string `gorm:"column:estate" json:"estate"`
	Name   string `gorm:"column:name" json:"name"`
	Sex    int    `gorm:"sex" json:"sex"`
}
func (s *Student) TableName() string {
	return "student"
}
```

### 2.查询一条数据

```
func (s *Student) FindOne(ctx context.Context, id int) (*Student, error) {
	var (
		studentres Student
		db         = mysql.FromContext(ctx).Model(&Student{})
	)
	curErr := db.Where("id = ?", id).Find(&studentres).Error
	if curErr != nil && curErr != gorm.ErrRecordNotFound {
		return &studentres, curErr
	}
	return &studentres, nil
}
```

### 3.查询多条数据

```
func (s *Student) FindMany(ctx context.Context, name string, page int, limit int) ([]Student, int64, error) {
	var (
		sturess []Student
		count   int64
		db      = mysql.FromContext(ctx).Model(&Student{})
	)
	var query string
	var args []interface{}
	query += "estate = ?"
	args = append(args, "valid")

	if name != "" {
		query += " and name LIKE ?"
		args = append(args, "%"+name+"%")
	}
	db.Where(query, args...).Count(&count)
	db.Where(query, args...).Limit(limit).Offset(limit * (page - 1)).Order("student.id desc").Find(&sturess)
	return sturess, count, nil
}
```

### 4.新增数据

```
func (s *Student) AddStudent(ctx context.Context) (int, error) {
	var db = mysql.FromContext(ctx).Model(&Student{})
	if err := db.Create(s).Error; err != nil {
		return 0, err
	}
	return s.ID, nil
}
```

### 5.非强制更新（0或空不修改）

```
func (s *Student) UpdateStudent(ctx context.Context) error {
	db := mysql.FromContext(ctx).Model(&Student{})
	if err := db.Where("id = ?", s.ID).Updates(s).Error; err != nil {
		return err
	}
	return nil
}
```

### 6.强制更新

```
func (s *Student) FUpdateStudent(ctx context.Context) error {
	db := mysql.FromContext(ctx).Model(&Student{})
	var params = map[string]interface{}{
		"name": s.Name,
		"sex":  s.Sex,
	}
	if err := db.Where("id = ?", s.ID).Updates(params).Error; err != nil {
		return err
	}
	return nil
}
```

### 7.强制删除

```
func (s *Student) DelStudent(ctx context.Context) error {
	db := mysql.FromContext(ctx).Model(&Student{})
	if err := db.Unscoped().Delete(&s).Error; err != nil {
		return err
	}
	return nil
}
```

## 三、相关资料

### 1.gorm文档地址

```
https://gorm.io/zh_CN/docs/index.html
```
