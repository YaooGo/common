package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
	"sync"
)

type Config struct {
	Data map[string]interface{}
}

var (
	config *Config
	mu     sync.RWMutex
)

//配置不支持热更新
func NewConfig(configfilepath ...string) error {
	if len(configfilepath) == 0 {
		configfilepath = []string{"./config.json"}
	}
	fileExt := strings.ToLower(path.Ext(configfilepath[0]))
	if fileExt != ".json" {
		fmt.Println("Config file must be in JSON format.")
		return errors.New("Config file must be in JSON format.")
	}
	filePtr, err := os.Open(configfilepath[0])
	if err != nil {
		fmt.Println("Fail to read config file:" + err.Error())
		return err
	}
	defer filePtr.Close()
	// 创建json解码器
	var data map[string]interface{}
	decoder := json.NewDecoder(filePtr)
	err = decoder.Decode(&data)
	if err != nil {
		fmt.Println("JSON parsing err:" + err.Error())
		return err
	}
	mu.Lock()
	config = &Config{
		Data: data,
	}
	mu.Unlock()
	return nil
}

func Load(name string, configObj interface{}) error {
	mu.RLock()
	if config == nil || config.Data == nil {
		mu.RUnlock()
		return errors.New("Config not initialized.")
	}
	v, ok := config.Data[name]
	mu.RUnlock()
	if !ok {
		return ErrConfigNotFound
	}
	resbyre, err := json.Marshal(v)
	if err != nil {
		return err
	}
	err = json.Unmarshal(resbyre, configObj)
	if err != nil {
		return err
	}
	return nil
}
func GetHost() string {
	mu.RLock()
	defer mu.RUnlock()
	if config == nil || config.Data == nil || config.Data["host"] == nil {
		return "127.0.0.1"
	}
	v, ok := (config.Data["host"]).(string)
	if !ok {
		return "127.0.0.1"
	}
	return v
}

func GetPort() string {
	mu.RLock()
	defer mu.RUnlock()
	if config == nil || config.Data == nil || config.Data["port"] == nil {
		return "8080"
	}
	v, ok := (config.Data["port"]).(string)
	if !ok {
		return "8080"
	}
	return v
}

func GetGrpcPort() string {
	mu.RLock()
	defer mu.RUnlock()
	if config == nil || config.Data == nil || config.Data["grpcport"] == nil {
		return "9090"
	}
	v, ok := (config.Data["grpcport"]).(string)
	if !ok {
		return "9090"
	}
	return v
}

func GetGinMode() string {
	mu.RLock()
	defer mu.RUnlock()
	if config == nil || config.Data == nil || config.Data["debugMode"] == nil {
		return "debug"
	}
	v, ok := (config.Data["debugMode"]).(bool)
	if !ok || v {
		return "debug"
	}
	return "release"
}

type HttpConfig struct {
	BaseUri string `json:"base_uri"`
	Timeout int    `json:"timeout"`
}

func GetClintConfig(name string) (*HttpConfig, error) {
	var httpconfig *HttpConfig
	mu.RLock()
	if config == nil || config.Data == nil || config.Data["client"] == nil {
		mu.RUnlock()
		return httpconfig, ErrConfigNotFound
	}
	clientRaw := config.Data["client"]
	mu.RUnlock()

	var tmpConfig map[string]HttpConfig
	resbyre, err := json.Marshal(clientRaw)
	if err != nil {
		return httpconfig, err
	}
	err = json.Unmarshal(resbyre, &tmpConfig)
	if err != nil {
		return httpconfig, err
	}
	v, ok := tmpConfig[name]
	if !ok {
		return httpconfig, fmt.Errorf("Config %s not found.", name)
	}
	if v.Timeout == 0 {
		v.Timeout = 20
	}
	return &v, nil
}
func GetALLConfig() map[string]interface{} {
	mu.RLock()
	defer mu.RUnlock()
	if config == nil {
		return nil
	}
	return config.Data
}

var ErrConfigNotFound = errors.New("config not found")
