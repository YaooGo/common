package redis

import (
	"errors"
	goredis "github.com/go-redis/redis/v8"
	log "github.com/sirupsen/logrus"
	"gitlabee.4dogs.cn/common/config"
	"sync"
)

type Settings struct {
	Default string   `json:"default"`
	Cluster []string `json:"cluster"`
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
	for k, v := range mapredisSetting {
		if v.Default != "" {
			DB[k] = initializeClient(v.Default)
			Cluster[k] = nil
		} else {
			DB[k] = nil
			Cluster[k] = initializeCluster(v.Cluster)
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

	if tmpName == "cluster" {
		Cluster["default"] = initializeCluster(params)
	} else {
		DB["default"] = initializeClient(params[0])
	}
}

func initializeClient(defaults string) *RdsClient {
	dbMutex.Lock()
	defer dbMutex.Unlock()
	opt, err := goredis.ParseURL(defaults)
	if err != nil {
		log.Panic(err)
	}
	redisClient := goredis.NewClient(opt)
	return &RdsClient{redisClient}
}

func initializeCluster(clusters []string) *RdsCluster {
	dbMutex.Lock()
	defer dbMutex.Unlock()
	clusterClient := goredis.NewClusterClient(&goredis.ClusterOptions{
		Addrs:    clusters,
		Password: "CM$ecThreat#2015",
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
	if !ok {
		return nil, errors.New(" cannot be found " + name[0] + " redis client")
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
	if !ok {
		return nil, errors.New(" cannot be found " + name[0] + " redis cluster")
	}
	return cluster, nil
}
