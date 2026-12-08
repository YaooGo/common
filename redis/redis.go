package redis

import (
	"context"
	"errors"
	"fmt"
	"github.com/YaooGo/common/config"
	goredis "github.com/go-redis/redis/v8"
	log "github.com/sirupsen/logrus"
	"strings"
	"sync"
	"time"
)

const (
	defaultDialTimeout  = 3 * time.Second
	defaultReadTimeout  = 3 * time.Second
	defaultWriteTimeout = 3 * time.Second
	defaultPoolTimeout  = 4 * time.Second
	defaultIdleTimeout  = 3 * time.Minute
	defaultMaxRetries   = 2
	defaultMinIdleConns = 5
	startupPingTimeout  = 2 * time.Second
)

type Settings struct {
	Default  string   `json:"default"`
	Cluster  []string `json:"cluster"`
	Password string   `json:"password"`
}

type RdsClient struct {
	*goredis.Client
}

type RdsCluster struct {
	*goredis.ClusterClient
}

var (
	DB      = make(map[string]*RdsClient, 0)
	Cluster = make(map[string]*RdsCluster, 0)
	dbMutex sync.RWMutex
)

func Setup() {
	if err := SetupWithError(); err != nil {
		log.Panic(err.Error())
	}
}

// SetupWithError 初始化 Redis 并返回错误，避免直接 panic 导致进程退出
func SetupWithError() error {
	var mapredisSetting = make(map[string]Settings, 0)
	if err := config.Load("redis", &mapredisSetting); err != nil {
		return fmt.Errorf("redis load config failed: %w", err)
	}
	if _, ok := mapredisSetting["default"]; !ok {
		return errors.New("redis config default is empty!")
	}

	newDB := make(map[string]*RdsClient)
	newCluster := make(map[string]*RdsCluster)
	for k, v := range mapredisSetting {
		if v.Default != "" {
			cli, err := buildClient(v.Default)
			if err != nil {
				closeClients(newDB, newCluster)
				return fmt.Errorf("redis init client %q failed: %w", k, err)
			}
			newDB[k] = cli
		} else {
			cls, err := buildCluster(v.Cluster, v.Password)
			if err != nil {
				closeClients(newDB, newCluster)
				return fmt.Errorf("redis init cluster %q failed: %w", k, err)
			}
			newCluster[k] = cls
		}
	}

	// 启动健康探测：仅打错误日志告警，不阻断/崩溃服务
	for k, cli := range newDB {
		pingWithWarn(k, cli)
	}
	for k, cls := range newCluster {
		pingWithWarn(k, cls)
	}

	dbMutex.Lock()
	oldDB := make(map[string]*RdsClient, len(newDB)+len(newCluster))
	oldCluster := make(map[string]*RdsCluster, len(newDB)+len(newCluster))
	for k, cli := range newDB {
		if prev := DB[k]; prev != nil {
			oldDB[k] = prev
		}
		if prev := Cluster[k]; prev != nil {
			oldCluster[k] = prev
		}
		DB[k] = cli
		delete(Cluster, k)
	}
	for k, cls := range newCluster {
		if prev := DB[k]; prev != nil {
			oldDB[k] = prev
		}
		if prev := Cluster[k]; prev != nil {
			oldCluster[k] = prev
		}
		delete(DB, k)
		Cluster[k] = cls
	}
	dbMutex.Unlock()

	closeClients(oldDB, oldCluster)
	return nil
}

func pingWithWarn(name string, pinger interface{ Ping(context.Context) *goredis.StatusCmd }) {
	ctx, cancel := context.WithTimeout(context.Background(), startupPingTimeout)
	defer cancel()
	if err := pinger.Ping(ctx).Err(); err != nil {
		log.Errorf("redis startup ping warning (key=%s): %v", name, err)
	}
}

func SetupByParam(params []string, setType ...string) {
	if len(params) == 0 {
		log.Panic("redis load config failed")
	}
	var tmpName string
	if len(setType) == 0 {
		tmpName = "default"
	} else {
		tmpName = setType[0]
	}

	if tmpName == "cluster" {
		cls := initializeCluster(params, "")
		pingWithWarn("default", cls)
		dbMutex.Lock()
		oldDB := DB["default"]
		oldCls := Cluster["default"]
		Cluster["default"] = cls
		delete(DB, "default")
		dbMutex.Unlock()
		if oldDB != nil {
			_ = oldDB.Close()
		}
		if oldCls != nil {
			_ = oldCls.Close()
		}
	} else {
		cli := initializeClient(params[0])
		pingWithWarn("default", cli)
		dbMutex.Lock()
		oldDB := DB["default"]
		oldCls := Cluster["default"]
		DB["default"] = cli
		delete(Cluster, "default")
		dbMutex.Unlock()
		if oldDB != nil {
			_ = oldDB.Close()
		}
		if oldCls != nil {
			_ = oldCls.Close()
		}
	}
}

func applyClientDefaults(opt *goredis.Options) {
	if opt.DialTimeout == 0 {
		opt.DialTimeout = defaultDialTimeout
	}
	if opt.ReadTimeout == 0 {
		opt.ReadTimeout = defaultReadTimeout
	}
	if opt.WriteTimeout == 0 {
		opt.WriteTimeout = defaultWriteTimeout
	}
	if opt.PoolTimeout == 0 {
		opt.PoolTimeout = defaultPoolTimeout
	}
	if opt.IdleTimeout == 0 {
		opt.IdleTimeout = defaultIdleTimeout
	}
	if opt.MaxRetries == 0 {
		opt.MaxRetries = defaultMaxRetries
	}
	if opt.MinIdleConns == 0 {
		opt.MinIdleConns = defaultMinIdleConns
	}
}

func buildClient(defaults string) (*RdsClient, error) {
	opt, err := goredis.ParseURL(defaults)
	if err != nil {
		return nil, err
	}
	applyClientDefaults(opt)
	redisClient := goredis.NewClient(opt)
	return &RdsClient{redisClient}, nil
}

func initializeClient(defaults string) *RdsClient {
	cli, err := buildClient(defaults)
	if err != nil {
		log.Panic(err)
	}
	return cli
}

func buildCluster(clusters []string, password string) (*RdsCluster, error) {
	if len(clusters) == 0 {
		return nil, errors.New("redis cluster addrs is empty")
	}
	addrs := make([]string, 0, len(clusters))
	clusterOpt := &goredis.ClusterOptions{
		Password:     password,
		DialTimeout:  defaultDialTimeout,
		ReadTimeout:  defaultReadTimeout,
		WriteTimeout: defaultWriteTimeout,
		PoolTimeout:  defaultPoolTimeout,
		IdleTimeout:  defaultIdleTimeout,
		MaxRetries:   defaultMaxRetries,
		MinIdleConns: defaultMinIdleConns,
	}
	for _, raw := range clusters {
		if strings.Contains(raw, "://") {
			opt, err := goredis.ParseURL(raw)
			if err != nil {
				return nil, err
			}
			addrs = append(addrs, opt.Addr)
			if clusterOpt.Password == "" && opt.Password != "" {
				clusterOpt.Password = opt.Password
			}
			if clusterOpt.Username == "" && opt.Username != "" {
				clusterOpt.Username = opt.Username
			}
			if opt.DialTimeout > 0 {
				clusterOpt.DialTimeout = opt.DialTimeout
			}
			if opt.ReadTimeout > 0 {
				clusterOpt.ReadTimeout = opt.ReadTimeout
			}
			if opt.WriteTimeout > 0 {
				clusterOpt.WriteTimeout = opt.WriteTimeout
			}
			if opt.MaxRetries > 0 {
				clusterOpt.MaxRetries = opt.MaxRetries
			}
		} else {
			addrs = append(addrs, raw)
		}
	}
	clusterOpt.Addrs = addrs
	clusterClient := goredis.NewClusterClient(clusterOpt)
	return &RdsCluster{clusterClient}, nil
}

func initializeCluster(clusters []string, password string) *RdsCluster {
	cls, err := buildCluster(clusters, password)
	if err != nil {
		log.Panic(err)
	}
	return cls
}

func closeClients(dbs map[string]*RdsClient, clusters map[string]*RdsCluster) error {
	var firstErr error
	for _, c := range dbs {
		if c != nil && c.Client != nil {
			if err := c.Close(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	for _, c := range clusters {
		if c != nil && c.ClusterClient != nil {
			if err := c.Close(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

// Close 优雅关闭所有已初始化的 Redis 单机与集群客户端
func Close() error {
	dbMutex.Lock()
	oldDB := DB
	oldCluster := Cluster
	DB = make(map[string]*RdsClient)
	Cluster = make(map[string]*RdsCluster)
	dbMutex.Unlock()
	return closeClients(oldDB, oldCluster)
}

func NewClient(name ...string) (*RdsClient, error) {
	dbMutex.RLock()
	defer dbMutex.RUnlock()

	var tmpName string
	if len(name) == 0 {
		tmpName = "default"
	} else {
		tmpName = name[0]
	}

	client, ok := DB[tmpName]
	if !ok || client == nil {
		return nil, errors.New(" cannot be found " + tmpName + " redis client")
	}
	return client, nil
}

func NewCluster(name ...string) (*RdsCluster, error) {
	dbMutex.RLock()
	defer dbMutex.RUnlock()

	var tmpName string
	if len(name) == 0 {
		tmpName = "default"
	} else {
		tmpName = name[0]
	}

	cluster, ok := Cluster[tmpName]
	if !ok || cluster == nil {
		return nil, errors.New(" cannot be found " + tmpName + " redis cluster")
	}
	return cluster, nil
}
