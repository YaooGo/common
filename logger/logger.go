package logger

import (
	"fmt"
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	log "github.com/sirupsen/logrus"
	"gitlabee.4dogs.cn/common/config"
	"path"
	"time"
)

type logConfig struct {
	Path    string `json:"path"`    //日志生成文件夹的路径
	Name    string `json:"name"`    //文件名前缀,最终格式示例{name}.20220411.log
	Maxage  int    `json:"maxage"`  //最大保存时间,单位天,超过会自动删除
	Maxsize int64  `json:"maxsize"` //最大保存时间,单位天,超过会自动删除
}

func Setup() error {
	var logconfig = getLogConfig()
	err := config.Load("logfile", logconfig)
	if err != nil {
		fmt.Println("Loading config file err:" + err.Error())
		return err
	}
	// 日志文件
	path := path.Join(logconfig.Path, logconfig.Name)
	writer, _ := rotatelogs.New(
		path+".%Y%m%d.log",
		rotatelogs.WithLinkName(path), // 生成软链，指向最新日志文件
		rotatelogs.WithMaxAge(time.Duration(logconfig.Maxage*24)*time.Hour), // 设置最大保存时间
		rotatelogs.WithRotationTime(24*time.Hour),                           // 设置日志切割时间间隔
		rotatelogs.WithRotationSize(1024*1024*logconfig.Maxsize),
	)
	log.SetOutput(writer)
	log.SetFormatter(&log.JSONFormatter{})
	return nil
}

func SetupByParam(paths, name string, maxage int, maxsize int64) {
	path := path.Join(paths, name)
	writer, _ := rotatelogs.New(
		path+".%Y%m%d.log",
		rotatelogs.WithLinkName(path),                             // 生成软链，指向最新日志文件
		rotatelogs.WithMaxAge(time.Duration(maxage*24)*time.Hour), // 设置最大保存时间
		rotatelogs.WithRotationTime(24*time.Hour),                 // 设置日志切割时间间隔
		rotatelogs.WithRotationSize(1024*1024*maxsize),
	)
	log.SetOutput(writer)
	log.SetFormatter(&log.JSONFormatter{})
}

func getLogConfig() *logConfig {
	return &logConfig{
		Path:    "./log",
		Name:    "log",
		Maxage:  14,
		Maxsize: 500,
	}
}
