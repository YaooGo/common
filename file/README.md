# file组件使用说明

## 一.文件基础操作功能列表

### 1.读取文件到字节流

> func ReadFile(path string) ([]byte, error)<br>
> 参数说明：<br>
> path——文件路径

### 2.写入字节流到文件

> func WriteFile(fileName string, strTest []byte) error<br>
> 参数说明：<br>
> fileName——文件路径<br>
> strTest—字节流

### 3.验证文件或目录是否存在

> func CheckFileExist(fileName string) bool<br>
> 参数说明：<br>
> fileName——文件路径

### 4.判断所给路径是否为文件夹

> func IsDir(path string) bool<br>
> 参数说明：<br>
> path——文件夹路径

### 5.判断所给路径是否为文件

> func IsFile(path string) bool <br>
> 参数说明：<br>
> path——文件路径

### 6.递归创建文件夹

> func CreateDir(filePath string) error <br>
> 参数说明：<br>
> path——文件夹路径

### 7.删除文件

> func RemoveFile(path string) error<br>
> 参数说明：<br>
> path——文件路径

### 8.获取一个随机的临时文件名

> func GetFileTmpName(preString string, rand int) string<br>
> 参数说明：<br>
> preString——临时文件名前缀
> rand——临时文件名中随机数位数

## 二.csv文件操作

### 1.从csv文件中读取csv数据

#### 函数说明

> func ReadCsv(filewithpath string) (data [][]string, err error)<br>
> 输入参数：<br>
> filewithpath——csv文件路径<br>
> 返回结果：<br>
> data——csv数据内容<br>
> err——错误信息<br>

#### 使用示例

```
import (
    "gitlabee.4dogs.cn/common/file"
)
datastring, err := file.ReadCsv("./tempPath.csv")
fmt.Println(stringp1, err)
```

#### 其他说明

> 该方法会自动将gbk格式自动转换为utf8<br>

### 2.从表单文件中读取csv数据

#### 函数说明

> func ReadCsvFromFormfile(file io.Reader) (data [][]string,err error)<br>
> 输入参数：<br>
> file——表单文件句柄<br>
> 返回结果：<br>
> data——csv数据内容<br>
> err——错误信息<br>

#### 使用示例

```
import (
    "gitlabee.4dogs.cn/common/file"
)

//控制器函数
func ReadCsvFromFormfile(c *gin.Context) {
    formfile, err := c.FormFile("filename") //上传文件的表单名称为filename
    if err != nil {
        log.Info("Receive form file err：" + err.Error())
        server.RespFail(c, 4000, "上传文件出错,错误原因："+err.Error())
        return
    }
    if formfile.Size > 1024*1024*10 { //文件大小校验
        log.Info("file is so big!")
        server.RespFail(c, 4000, "文件不能超过10M")
        return
    }
    suffix := filepath.Ext(formfile.Filename) //文件类型校验
    if suffix != ".csv" {
        log.Info("file suffix err!")
        server.RespFail(c, 4000, "文件类型错误")
        return
    }
    files, err := formfile.Open()
    if err != nil {
        log.Info("file open fail!")
        server.RespFail(c, 4000, "文件读取失败")
        return
    }
    defer files.Close() //记得关闭文件
    data, err := file.ReadCsvFromFormfile(files)
    fmt.Println(data, err)
}
```

#### 其他说明

> 该方法会自动将gbk格式自动转换为utf8<br>

### 3.生成csv文件

#### 函数说明

> func CreateCsv(data [][]string, filepath string)(err error)<br>
> 输入参数：<br>
> data——写入数据<br>
> filepath——文件路径<br>
> 返回结果：<br>
> err——错误信息<br>

#### 使用示例

```
import (
    "gitlabee.4dogs.cn/common/file"
)
var data = [][]string{
    []string{"列1", "列2", "列3", "列4", "列5"},
    []string{"列1", "列2", "列3", "列4", "列5"},
}
err := file.CreateCsv(data, "./test2.csv")
fmt.Println(err)
```

#### 其他说明

> 如果filepath不存在，会新建该文件，否则追加数据；
