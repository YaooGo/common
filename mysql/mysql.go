package mysql

import (
	"context"
	"errors"
	"fmt"
	log "github.com/sirupsen/logrus"
	"github.com/YaooGo/common/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"gorm.io/plugin/dbresolver"
	"sync"
	"time"
)

var (
	mysqlDebug  bool
	reloadMutex sync.RWMutex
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
			reloadMutex.Lock()
			DB = new(Database)
			reloadMutex.Unlock()
			log.Info("deregister orm module...")
		} else {
			log.Info("reload mysql config failed, ignore current reload mysql operation.")
		}
		return
	}

	initialize(dbSettings)
	log.Info("orm reloaded success.")
}

func initialize(dbSettings []DatabaseSetting) {
	if len(dbSettings) == 0 {
		log.Panic("mysql config is empty")
	}
	var err error
	var defaultDBSetting *DatabaseSetting

	for i := range dbSettings {
		if dbSettings[i].Name == "default" {
			defaultDBSetting = &dbSettings[i]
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

	maxIdleConns := defaultDBSetting.MaxIdleConns
	maxOpenConns := defaultDBSetting.MaxOpenConns
	if maxOpenConns == 0 {
		maxOpenConns = 32
	}
	if maxIdleConns == 0 {
		maxIdleConns = 10
	}
	if maxIdleConns > maxOpenConns {
		maxIdleConns = maxOpenConns
	}

	dials := make([]gorm.Dialector, 0, len(defaultDBSetting.Slaves))
	for _, slave := range defaultDBSetting.Slaves {
		dials = append(dials, mysql.Open(slave))
	}
	plugin := dbresolver.Register(dbresolver.Config{
		Replicas: dials,
	}).SetMaxIdleConns(maxIdleConns).SetMaxOpenConns(maxOpenConns).SetConnMaxLifetime(time.Hour)

	for _, v := range dbSettings {
		slaveDials := make([]gorm.Dialector, 0, len(v.Slaves))
		for _, slave := range v.Slaves {
			slaveDials = append(slaveDials, mysql.Open(slave))
		}
		plugin.Register(dbresolver.Config{
			Sources:  []gorm.Dialector{mysql.Open(v.Master)},
			Replicas: slaveDials,
		}, v.Name)
	}

	err = gormDB.Use(plugin)
	if err != nil {
		log.Panic(fmt.Sprintf("db use slave failed, err: %v", err))
	}

	reloadMutex.RLock()
	registeredPlugs := append([]gorm.Plugin(nil), plugs...)
	reloadMutex.RUnlock()
	for _, plug := range registeredPlugs {
		err = gormDB.Use(plug)
		if err != nil {
			log.Panic(fmt.Sprintf("db use plug:%s failed", plug.Name()))
		}
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		log.Panic(fmt.Sprintf("get sql db failed, err: %v", err))
	}

	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Hour)

	db := &Database{DB: gormDB}
	if mysqlDebug {
		db.DB = db.DB.Debug()
	}

	reloadMutex.Lock()
	DB = db
	reloadMutex.Unlock()
}

func NewContext(ctx context.Context, db *gorm.DB) context.Context {
	return context.WithValue(ctx, dbKey{}, db)
}

func GetDB() *gorm.DB {
	reloadMutex.RLock()
	defer reloadMutex.RUnlock()
	if DB == nil {
		return nil
	}
	return DB.DB
}

func FromContext(ctx context.Context, name ...string) *gorm.DB {
	var ctxDB *gorm.DB
	if ctx != nil {
		if db := ctx.Value(dbKey{}); db != nil {
			if ins, ok := db.(*gorm.DB); ok && ins != nil {
				if ins.Statement != nil && isTransaction(ins.Statement.ConnPool) {
					return ins
				}
				ctxDB = ins
			}
		}
	}

	reloadMutex.RLock()
	currentDB := DB
	reloadMutex.RUnlock()

	if len(name) > 0 {
		if currentDB == nil {
			return nil
		}
		return currentDB.Use(name[0])
	}

	if ctxDB != nil {
		return ctxDB
	}
	if currentDB == nil {
		return nil
	}
	return currentDB.DB
}
func isTransaction(connPool gorm.ConnPool) bool {
	_, ok := connPool.(gorm.TxCommitter)
	return ok
}

func (db *Database) Use(name string) *gorm.DB {
	reloadMutex.RLock()
	defer reloadMutex.RUnlock()
	if db == nil || db.DB == nil {
		return nil
	}
	return db.Clauses(dbresolver.Use(name))
}

func (db *Database) UseMaster() *gorm.DB {
	reloadMutex.RLock()
	defer reloadMutex.RUnlock()
	if db == nil || db.DB == nil {
		return nil
	}
	return db.Clauses(dbresolver.Write)
}

func RegisterPlug(plugin gorm.Plugin) {
	reloadMutex.Lock()
	defer reloadMutex.Unlock()
	plugs = append(plugs, plugin)
}
