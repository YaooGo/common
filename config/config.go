package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
)

type Config struct {
	Data map[string]interface{}
}

var config *Config

//配置不支持热更新
func NewConfig(configfilepath ...string) error {
	config = &Config{
		Data: nil,
	}
	if len(configfilepath) == 0 {
		configfilepath = []string{"./config.json"}
	}
	fileExt := path.Ext(configfilepath[0])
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
	decoder := json.NewDecoder(filePtr)
	err = decoder.Decode(&config.Data)
	if err != nil {
		fmt.Println("JSON parsing err:" + err.Error())
		return err
	}
	return nil
}

func Load(name string, configObj interface{}) error {
	if config.Data == nil {
		return errors.New("Config not initialized.")
	}
	v, ok := config.Data[name]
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
	if config.Data == nil || config.Data["host"] == nil {
		return "127.0.0.1"
	}
	v, ok := (config.Data["host"]).(string)
	if !ok {
		return "127.0.0.1"
	}
	return v
}

func GetPort() string {
	if config.Data == nil || config.Data["port"] == nil {
		return "8080"
	}
	v, ok := (config.Data["port"]).(string)
	if !ok {
		return "8080"
	}
	return v
}

func GetGrpcPort() string {
	if config.Data == nil || config.Data["grpcport"] == nil {
		return "9090"
	}
	v, ok := (config.Data["grpcport"]).(string)
	if !ok {
		return "9090"
	}
	return v
}

func GetGinMode() string {
	if config.Data == nil || config.Data["debugMode"] == nil {
		return "debug"
	}
	v, ok := (config.Data["debugMode"]).(bool)
	if !ok || v == true {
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
	if config.Data == nil || config.Data["client"] == nil {
		return httpconfig, ErrConfigNotFound
	}
	var tmpConfig map[string]HttpConfig
	resbyre, err := json.Marshal(config.Data["client"])
	if err != nil {
		return httpconfig, err
	}
	err = json.Unmarshal(resbyre, &tmpConfig)
	if err != nil {
		return httpconfig, err
	}
	v, ok := tmpConfig[name]
	if !ok {
		return httpconfig, errors.New(fmt.Sprintf("Config %s not found.", name))
	}
	if v.Timeout == 0 {
		v.Timeout = 20
	}
	return &v, nil
}
func GetALLConfig() map[string]interface{} {
	return config.Data
}

var ErrConfigNotFound = errors.New("config not found")
