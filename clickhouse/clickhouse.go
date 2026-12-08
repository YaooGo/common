package clickhouse

import (
	"database/sql"
	"errors"
	"github.com/YaooGo/common/config"
	log "github.com/sirupsen/logrus"
	"gorm.io/driver/clickhouse"
	"gorm.io/gorm"
	"strings"
	"sync"
	"time"
)

type PoolConfig struct {
	MaxIdleConns   int `json:"max_idle_conns"`
	MaxOpenConns   int `json:"max_open_conns"`
	ConnMaxIdleSec int `json:"conn_max_idle_sec"`
	ConnMaxLifeSec int `json:"conn_max_life_sec"`
}

var (
	ckConn  *gorm.DB
	ckMutex sync.RWMutex
)

func normalizeDSN(raw string) string {
	dsn := strings.TrimSpace(raw)
	if dsn == "" {
		return ""
	}
	if !strings.HasPrefix(dsn, "clickhouse://") {
		dsn = "clickhouse://" + dsn
	}
	return dsn
}

func resolvePoolConfig(cfg PoolConfig) (maxIdle, maxOpen int, maxIdleTime, maxLifeTime time.Duration) {
	maxOpen = cfg.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = 20
	}
	maxIdle = cfg.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = 5
	}
	if maxIdle > maxOpen {
		maxIdle = maxOpen
	}
	if cfg.ConnMaxIdleSec > 0 {
		maxIdleTime = time.Duration(cfg.ConnMaxIdleSec) * time.Second
	} else {
		maxIdleTime = 2 * time.Minute
	}
	if cfg.ConnMaxLifeSec > 0 {
		maxLifeTime = time.Duration(cfg.ConnMaxLifeSec) * time.Second
	} else {
		maxLifeTime = 10 * time.Minute
	}
	return maxIdle, maxOpen, maxIdleTime, maxLifeTime
}

func Setup() (*sql.DB, error) {
	ckMutex.Lock()
	defer ckMutex.Unlock()
	return setupLocked()
}

func setupLocked() (*sql.DB, error) {
	var rawDSN string
	if err := config.Load("clickhouse", &rawDSN); err != nil {
		log.Info("reload clickhouse config failed,err:" + err.Error())
		return nil, err
	}
	dsn := normalizeDSN(rawDSN)
	if dsn == "" {
		return nil, errors.New("clickhouse dsn is empty")
	}
	//var dsn = "clickhouse://default:@127.0.0.1:9000/default?dial_timeout=5s&max_execution_time=60"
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

	var poolCfg PoolConfig
	_ = config.Load("clickhouse_pool", &poolCfg)
	maxIdle, maxOpen, maxIdleTime, maxLifeTime := resolvePoolConfig(poolCfg)

	ckDB.SetMaxIdleConns(maxIdle)         // 设置可空闲的最大连接数，随时等待调用
	ckDB.SetMaxOpenConns(maxOpen)         // 设置连接池的最大连接数
	ckDB.SetConnMaxIdleTime(maxIdleTime)  // 提前回收空闲连接，防止服务端/网关静默断开导致 EOF
	ckDB.SetConnMaxLifetime(maxLifeTime)  // 连接的最长存活期

	oldConn := ckConn
	ckConn = conn
	if oldConn != nil {
		if oldSQLDB, err := oldConn.DB(); err == nil && oldSQLDB != nil {
			_ = oldSQLDB.Close()
		}
	}
	return ckDB, nil
}

func NewClient() (*gorm.DB, error) {
	ckMutex.RLock()
	conn := ckConn
	ckMutex.RUnlock()
	if conn != nil {
		return conn, nil
	}

	ckMutex.Lock()
	defer ckMutex.Unlock()
	if ckConn != nil {
		return ckConn, nil
	}
	if _, err := setupLocked(); err != nil {
		return nil, err
	}
	return ckConn, nil
}

// Close 优雅关闭 ClickHouse 连接池
func Close() error {
	ckMutex.Lock()
	conn := ckConn
	ckConn = nil
	ckMutex.Unlock()
	if conn == nil {
		return nil
	}
	sqlDB, err := conn.DB()
	if err != nil || sqlDB == nil {
		return err
	}
	return sqlDB.Close()
}
