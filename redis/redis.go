package redis

import (
	"errors"
	"github.com/YaooGo/common/config"
	goredis "github.com/go-redis/redis/v8"
	log "github.com/sirupsen/logrus"
	"strings"
	"sync"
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
	var mapredisSetting = make(map[string]Settings, 0)
	if err := config.Load("redis", &mapredisSetting); err != nil {
		log.Panic("redis load config failed")
	}
	if _, ok := mapredisSetting["default"]; !ok {
		log.Panic("redis config default is empty!")
	}
	dbMutex.Lock()
	defer dbMutex.Unlock()
	for k, v := range mapredisSetting {
		if v.Default != "" {
			DB[k] = initializeClient(v.Default)
			delete(Cluster, k)
		} else {
			delete(DB, k)
			Cluster[k] = initializeCluster(v.Cluster, v.Password)
		}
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

	dbMutex.Lock()
	defer dbMutex.Unlock()
	if tmpName == "cluster" {
		Cluster["default"] = initializeCluster(params, "")
		delete(DB, "default")
	} else {
		DB["default"] = initializeClient(params[0])
		delete(Cluster, "default")
	}
}

func initializeClient(defaults string) *RdsClient {
	opt, err := goredis.ParseURL(defaults)
	if err != nil {
		log.Panic(err)
	}
	redisClient := goredis.NewClient(opt)
	return &RdsClient{redisClient}
}

func initializeCluster(clusters []string, password string) *RdsCluster {
	addrs := make([]string, 0, len(clusters))
	username := ""
	for _, raw := range clusters {
		if strings.Contains(raw, "://") {
			opt, err := goredis.ParseURL(raw)
			if err != nil {
				log.Panic(err)
			}
			addrs = append(addrs, opt.Addr)
			if password == "" && opt.Password != "" {
				password = opt.Password
			}
			if username == "" && opt.Username != "" {
				username = opt.Username
			}
		} else {
			addrs = append(addrs, raw)
		}
	}
	clusterClient := goredis.NewClusterClient(&goredis.ClusterOptions{
		Addrs:    addrs,
		Username: username,
		Password: password,
	})
	return &RdsCluster{clusterClient}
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
