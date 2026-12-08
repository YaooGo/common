package mysql

import (
	"context"
	"errors"
	"fmt"
	"github.com/YaooGo/common/config"
	log "github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
	"gorm.io/plugin/dbresolver"
	"strings"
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
	Name           string   `json:"name"`
	MaxIdleConns   int      `json:"max_idle_conns"`
	MaxOpenConns   int      `json:"max_open_conns"`
	ConnMaxIdleSec int      `json:"conn_max_idle_sec"`
	ConnMaxLifeSec int      `json:"conn_max_life_sec"`
	Master         string   `json:"master"`
	Slaves         []string `json:"slaves"`
}

func Setup() {
	if err := SetupWithError(); err != nil {
		log.Panic(err.Error())
	}
}

// SetupWithError 初始化 MySQL 并返回错误，避免直接 panic 导致进程退出
func SetupWithError() error {
	dbSettings := make([]DatabaseSetting, 0, 1)
	if err := config.Load("mysql", &dbSettings); err != nil {
		return fmt.Errorf("Loading config file err: %w", err)
	}
	var debug bool
	if err := config.Load("mysql_debug", &debug); err != nil {
		debug = false
	}
	reloadMutex.Lock()
	mysqlDebug = debug
	reloadMutex.Unlock()
	return initializeWithError(dbSettings)
}

func formatParamDSN(params string) string {
	if strings.Contains(params, "?") {
		return params
	}
	return params + "?charset=utf8mb4&parseTime=True&loc=Local"
}

func SetupByParam(params string) {
	dsn := formatParamDSN(params)
	var dbSettings = []DatabaseSetting{
		{
			Name:   "default",
			Master: dsn,
			Slaves: []string{dsn},
		},
	}
	reloadMutex.Lock()
	mysqlDebug = false
	reloadMutex.Unlock()
	initialize(dbSettings)
}

func reLoadMysql(name string) {
	log.Info("starting reload orm...")
	dbSettings := make([]DatabaseSetting, 0, 1)
	if err := config.Load(name, &dbSettings); err != nil {
		if errors.Is(err, config.ErrConfigNotFound) {
			reloadMutex.Lock()
			oldDB := DB
			DB = new(Database)
			reloadMutex.Unlock()
			closeDatabase(oldDB)
			log.Info("deregister orm module...")
		} else {
			log.Warnf("reload mysql config failed, keep existing connection pool: %v", err)
		}
		return
	}

	if err := initializeWithError(dbSettings); err != nil {
		log.Errorf("reload mysql failed, keep existing connection pool: %v", err)
		return
	}
	log.Info("orm reloaded success.")
}

func resolvePoolSettings(setting *DatabaseSetting) (maxIdle, maxOpen int, maxIdleTime, maxLifeTime time.Duration) {
	maxOpen = setting.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = 32
	}
	maxIdle = setting.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = 10
	}
	if maxIdle > maxOpen {
		maxIdle = maxOpen
	}
	if setting.ConnMaxIdleSec > 0 {
		maxIdleTime = time.Duration(setting.ConnMaxIdleSec) * time.Second
	} else {
		maxIdleTime = 5 * time.Minute
	}
	if setting.ConnMaxLifeSec > 0 {
		maxLifeTime = time.Duration(setting.ConnMaxLifeSec) * time.Second
	} else {
		maxLifeTime = 30 * time.Minute
	}
	return maxIdle, maxOpen, maxIdleTime, maxLifeTime
}

func initialize(dbSettings []DatabaseSetting) {
	if err := initializeWithError(dbSettings); err != nil {
		log.Panic(err.Error())
	}
}

func initializeWithError(dbSettings []DatabaseSetting) error {
	if len(dbSettings) == 0 {
		return errors.New("mysql config is empty")
	}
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
		return fmt.Errorf("orm open master node failed, err: %w", err)
	}

	maxIdleConns, maxOpenConns, connMaxIdleTime, connMaxLifetime := resolvePoolSettings(defaultDBSetting)

	dials := make([]gorm.Dialector, 0, len(defaultDBSetting.Slaves))
	for _, slave := range defaultDBSetting.Slaves {
		dials = append(dials, mysql.Open(slave))
	}
	plugin := dbresolver.Register(dbresolver.Config{
		Replicas: dials,
	}).
		SetMaxIdleConns(maxIdleConns).
		SetMaxOpenConns(maxOpenConns).
		SetConnMaxIdleTime(connMaxIdleTime).
		SetConnMaxLifetime(connMaxLifetime)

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

	if err = gormDB.Use(plugin); err != nil {
		closeDatabase(&Database{DB: gormDB})
		return fmt.Errorf("db use slave failed, err: %w", err)
	}

	reloadMutex.RLock()
	registeredPlugs := append([]gorm.Plugin(nil), plugs...)
	debug := mysqlDebug
	reloadMutex.RUnlock()
	for _, plug := range registeredPlugs {
		if err = gormDB.Use(plug); err != nil {
			closeDatabase(&Database{DB: gormDB})
			return fmt.Errorf("db use plug:%s failed: %w", plug.Name(), err)
		}
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return fmt.Errorf("get sql db failed, err: %w", err)
	}

	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetConnMaxIdleTime(connMaxIdleTime)
	sqlDB.SetConnMaxLifetime(connMaxLifetime)

	db := &Database{DB: gormDB}
	if debug {
		db.DB = db.DB.Debug()
	}

	reloadMutex.Lock()
	oldDB := DB
	DB = db
	reloadMutex.Unlock()

	closeDatabase(oldDB)
	return nil
}

func closeDatabase(db *Database) error {
	if db == nil || db.DB == nil {
		return nil
	}
	sqlDB, err := db.DB.DB()
	if err != nil || sqlDB == nil {
		return err
	}
	return sqlDB.Close()
}

// Close 优雅关闭 MySQL 连接池
func Close() error {
	reloadMutex.Lock()
	oldDB := DB
	DB = nil
	reloadMutex.Unlock()
	return closeDatabase(oldDB)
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
