package mysql

import (
	"context"
	"errors"
	"fmt"
	log "github.com/sirupsen/logrus"
	"gitlabee.4dogs.cn/common/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"gorm.io/plugin/dbresolver"
	"sync"
	"time"
)

var (
	mysqlDebug  bool
	reload      bool
	reloadMutex sync.Mutex
	plugs       = make([]gorm.Plugin, 0)
	DB          *Database
)

type dbKey struct{}

type Database struct {
	*gorm.DB
}

type DatabaseSetting struct {
	Name         string   `json:"name"`
	MaxIdleConns int      `json:"max_idle_conns"`
	MaxOpenConns int      `json:"max_open_conns"`
	Master       string   `json:"master"`
	Slaves       []string `json:"slaves"`
}

func Setup() {
	var err error
	dbSettings := make([]DatabaseSetting, 1)
	err = config.Load("mysql", &dbSettings) //加载数据库配置
	if err != nil {
		log.Panic("Loading config file err:" + err.Error())
	}
	if err := config.Load("mysql_debug", &mysqlDebug); err != nil {
		mysqlDebug = false
	}
	initialize(dbSettings)
}

func SetupByParam(params string) {
	var dbSettings = []DatabaseSetting{
		DatabaseSetting{
			Name:   "default",
			Master: params + "?charset=utf8mb4&parseTime=True&loc=Local",
			Slaves: []string{params + "?charset=utf8mb4&parseTime=True&loc=Local"},
		},
	}
	mysqlDebug = false
	initialize(dbSettings)
}

func reLoadMysql(name string) {
	log.Info("starting reload orm...")
	dbSettings := make([]DatabaseSetting, 1)
	if err := config.Load(name, &dbSettings); err != nil {
		if errors.Is(err, config.ErrConfigNotFound) {
			DB = new(Database)
			log.Info("deregister orm module...")
		} else {
			log.Info("reload mysql config failed, ignore current reload mysql operation.")
		}
		return
	}

	// just for orm.FromContext() func add lock judgement.
	reload = true
	initialize(dbSettings)
	reload = false
	log.Info("orm reloaded success.")
}

func initialize(dbSettings []DatabaseSetting) {
	var err error
	var defaultDBSetting *DatabaseSetting

	for _, v := range dbSettings {
		if v.Name == "default" {
			defaultDBSetting = &v
			break
		}
	}
	if defaultDBSetting == nil {
		defaultDBSetting = &dbSettings[0]
		dbSettings = dbSettings[1:]
	}

	gormDB, err := gorm.Open(mysql.Open(defaultDBSetting.Master), &gorm.Config{
		SkipDefaultTransaction: true,                                       //全局禁用默认事务
		NamingStrategy:         schema.NamingStrategy{SingularTable: true}, //使用单数表名，启用该选项，此时，`User` 的表名应该是 `user`
		//Logger:                 logger.NewXZLogBridge(),
	})
	if err != nil {
		log.Panic(fmt.Sprintf("orm open master node failed, err: %v", err))
	}
	dials := make([]gorm.Dialector, len(defaultDBSetting.Slaves))
	for _, slave := range defaultDBSetting.Slaves {
		dials = append(dials, mysql.Open(slave))
	}
	plugin := dbresolver.Register(dbresolver.Config{
		Replicas: dials,
	})

	for _, v := range dbSettings {
		dials := make([]gorm.Dialector, 0, len(v.Slaves))
		for _, slave := range v.Slaves {
			dials = append(dials, mysql.Open(slave))
		}
		plugin.Register(dbresolver.Config{
			Sources:  []gorm.Dialector{mysql.Open(v.Master)},
			Replicas: dials,
		}, v.Name)
	}

	err = gormDB.Use(plugin)
	if err != nil {
		log.Panic(fmt.Sprintf("db use slave failed, err: %v", err))
	}

	if len(plugs) > 0 {
		for _, plug := range plugs {
			err = gormDB.Use(plug)
			if err != nil {
				log.Panic(fmt.Sprintf("db use plug:%s failed", plug.Name()))
			}
		}
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		log.Panic(fmt.Sprintf("get sql db failed, err: %v", err))
	}

	if defaultDBSetting.MaxIdleConns == 0 {
		defaultDBSetting.MaxIdleConns = 60
	}
	if defaultDBSetting.MaxOpenConns == 0 {
		defaultDBSetting.MaxOpenConns = 32
	}

	sqlDB.SetMaxIdleConns(defaultDBSetting.MaxIdleConns)
	sqlDB.SetMaxOpenConns(defaultDBSetting.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	DB = &Database{DB: gormDB}
	if mysqlDebug {
		DB.DB = DB.DB.Debug()
	}

}

func NewContext(ctx context.Context, db *gorm.DB) context.Context {
	return context.WithValue(ctx, dbKey{}, db)
}

func GetDB() *gorm.DB {
	return DB.DB
}

func FromContext(ctx context.Context, name ...string) *gorm.DB {
	if reload {
		reloadMutex.Lock()
		defer reloadMutex.Unlock()
	}

	ins := DB.DB
	if db := ctx.Value(dbKey{}); db != nil {
		ins = db.(*gorm.DB)
		if isTransaction(ins.Statement.ConnPool) {
			return ins
		}
	}

	if len(name) > 0 {
		return DB.Use(name[0])
	}

	return ins

}
func isTransaction(connPool gorm.ConnPool) bool {
	_, ok := connPool.(gorm.TxCommitter)
	return ok
}

func (db *Database) Use(name string) *gorm.DB {
	if reload {
		reloadMutex.Lock()
		defer reloadMutex.Unlock()
	}

	return db.Clauses(dbresolver.Use(name))
}

func (db *Database) UseMaster() *gorm.DB {
	if reload {
		reloadMutex.Lock()
		defer reloadMutex.Unlock()
	}

	return db.Clauses(dbresolver.Write)
}

func RegisterPlug(plugin gorm.Plugin) {
	plugs = append(plugs, plugin)
}
