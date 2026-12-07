package file

import (
	"errors"
	"math/rand"
	"os"
	"strconv"
	"time"
)

//读取文件到二进制
func ReadFile(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	return content, err
}

//写入二进制到文件
func WriteFile(fileName string, strTest []byte) error {
	f, err := os.OpenFile(fileName, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		return err
	}
	if _, err = f.Write(strTest); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

//验证文件（目录）是否存在
func CheckFileExist(fileName string) bool {
	_, err := os.Stat(fileName)
	return err == nil || !errors.Is(err, os.ErrNotExist)
}

// 判断所给路径是否为文件夹
func IsDir(path string) bool {
	s, err := os.Stat(path)
	if err != nil {
		return false
	}
	return s.IsDir()
}

// 判断所给路径是否为文件
func IsFile(path string) bool {
	s, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !s.IsDir()
}

//调用os.MkdirAll递归创建文件夹
func CreateDir(path string) error {
	if !CheckFileExist(path) {
		err := os.MkdirAll(path, os.ModePerm)
		return err
	}
	return nil
}

//删除文件
func RemoveFile(path string) error {
	return os.Remove(path)
}

//获取一个随机的临时文件名
func GetFileTmpName(preString string, rand int) string {
	timeUnixNano := time.Now().UnixNano()
	timeString := strconv.FormatInt(timeUnixNano, 10)

	return preString + "_" + timeString + "_" + GetRandomString(rand)
}

func GetRandomString(n int) string {
	if n <= 0 {
		return ""
	}
	const str = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, n)
	for i := 0; i < n; i++ {
		result[i] = str[rand.Intn(len(str))]
	}
	return string(result)
}
