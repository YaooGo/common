package clickhouse

import (
	"database/sql"
	log "github.com/sirupsen/logrus"
	"github.com/YaooGo/common/config"
	"gorm.io/driver/clickhouse"
	"gorm.io/gorm"
	"time"
)

var (
	ckConn *gorm.DB
)

func Setup() (*sql.DB, error) {
	var dsn string
	if err := config.Load("clickhouse", &dsn); err != nil {
		log.Info("reload clickhouse config failed,err:" + err.Error())
		return nil, err
	}
	dsn = "clickhouse://" + dsn
	//var dsn = "clickhouse://default:@192.168.0.187:9000/default?dial_timeout=5s&max_execution_time=60"
	conn, err := gorm.Open(clickhouse.New(clickhouse.Config{
		DSN:                       dsn,
		DisableDatetimePrecision:  true,     // disable datetime64 precision, not supported before clickhouse 20.4
		DontSupportRenameColumn:   true,     // rename column not supported before clickhouse 20.4
		SkipInitializeWithVersion: false,    // smart configure based on used version
		DefaultGranularity:        3,        // 1 granule = 8192 rows
		DefaultCompression:        "LZ4",    // default compression algorithm. LZ4 is lossless
		DefaultIndexType:          "minmax", // index stores extremes of the expression
		DefaultTableEngineOpts:    "ENGINE=MergeTree() ORDER BY tuple()",
	}), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	ckDB, err := conn.DB()
	if err != nil {
		return nil, err
	}
	ckDB.SetMaxIdleConns(2)                    // 设置可空闲的最大连接数，随时等待调用
	ckDB.SetMaxOpenConns(10)                   // 设置连接池的最大连接数，不配置，默认为 0，就是不限制
	ckDB.SetConnMaxLifetime(time.Second * 600) // 连接的最长存活期，超过这个时间，连接将会重置，不再被复用，不配置默认就是永不过期
	ckConn = conn
	return ckDB, nil
}

func NewClient() (*gorm.DB, error) {
	var ckDB *sql.DB

	if ckConn == nil {
		if db, err := Setup(); err != nil {
			return nil, err
		} else {
			ckDB = db
		}
	} else if db, err := ckConn.DB(); err != nil {
		if db, err := Setup(); err != nil {
			return nil, err
		} else {
			ckDB = db
		}
	} else {
		ckDB = db
	}

	if err := ckDB.Ping(); err != nil {
		_ = ckDB.Close()

		if db, err := Setup(); err != nil {
			return nil, err
		} else {
			ckDB = db
		}
	}
	return ckConn, nil
}
