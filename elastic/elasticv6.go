package elastic

import (
	"context"
	"errors"
	"github.com/olivere/elastic"
	log "github.com/sirupsen/logrus"
	"gitlabee.4dogs.cn/common/config"
	"sync"
)

type Elastic struct {
	Client *elastic.Client
	host   string
}

var (
	ElasticMap = make(map[string]*Elastic, 0)
	dbMutex    sync.RWMutex
)

//Connect
func Connect(ip string) (*Elastic, error) {
	dbMutex.Lock()
	defer dbMutex.Unlock()
	client, err := elastic.NewClient(
		elastic.SetSniff(false),
		elastic.SetURL(ip))
	if err != nil {
		return nil, err
	}
	_, _, err = client.Ping(ip).Do(context.Background())
	if err != nil {
		return nil, err
	}
	_, err = client.ElasticsearchVersion(ip)
	if err != nil {
		return nil, err
	}
	es := &Elastic{
		Client: client,
		host:   ip,
	}
	return es, nil
}

func Setup() {
	dbSettings := make(map[string][]string, 1)
	err := config.Load("elastic", &dbSettings) //load database config
	if err != nil {
		log.Panic("Loading config file err:" + err.Error())
	}
	if _, ok := dbSettings["default"]; !ok {
		log.Panic("redis config default is empty!")
	}
	for name, setting := range dbSettings {
		for _, ip := range setting {
			es, err := Connect(ip)
			if err != nil { //skip if connection error
				log.Info("config connect err skip ip:" + ip)
				continue
			} else {
				ElasticMap[name] = es
				continue
			}
		}
	}
	if len(ElasticMap) == 0 {
		log.Println("no config can be es linked")
		return
	}
}

func NewClient(name ...string) (*elastic.Client, error) {
	dbMutex.RLock()
	defer dbMutex.RUnlock()

	var tmpName string
	if len(name) == 0 {
		tmpName = "default"
	} else {
		tmpName = name[0]
	}
	client, ok := ElasticMap[tmpName]
	if !ok {
		return nil, errors.New(" cannot be found " + name[0] + " es client")
	}
	return client.Client, nil
}
