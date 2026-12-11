# file 文件组件

`github.com/YaooGo/common/file` 提供常用的文件/目录操作封装，以及 CSV 文件读写能力（支持自动去除 UTF-8 BOM 和 GBK 转 UTF-8）。

## 一、文件基础操作

| 函数签名 | 说明 |
| :--- | :--- |
| `ReadFile(path string) ([]byte, error)` | 读取文件全部内容到字节切片 |
| `WriteFile(fileName string, strTest []byte) error` | 将字节切片写入文件（不存在则创建，已存在则以 `O_APPEND` 方式**追加**写入） |
| `CheckFileExist(fileName string) bool` | 判断文件或目录是否存在 |
| `IsDir(path string) bool` | 判断路径是否为目录 |
| `IsFile(path string) bool` | 判断路径是否为普通文件 |
| `CreateDir(path string) error` | 递归创建目录（若已存在则直接返回 `nil`） |
| `RemoveFile(path string) error` | 删除指定文件或空目录 |
| `GetFileTmpName(preString string, rand int) string` | 生成随机临时文件名，格式为 `<preString>_<UnixNano>_<随机串>` |
| `GetRandomString(n int) string` | 生成指定长度的字母数字随机字符串 |

## 二、CSV 便捷操作

### 1. 读取本地 CSV 文件

```go
func ReadCsv(filepath string) ([][]string, error)
```

- `filepath`：CSV 文件路径。
- 返回二维字符串切片 `[][]string`，会自动去除首行首列的 UTF-8 BOM（`\xEF\xBB\xBF`），并将非 UTF-8 单元格按 GBK 解码为 UTF-8。

```go
import (
	"fmt"

	"github.com/YaooGo/common/file"
)

data, err := file.ReadCsv("./demo.csv")
if err != nil {
	return err
}
fmt.Println(data)
```

### 2. 从上传表单读取 CSV 数据

```go
func ReadCsvFromFormfile(file io.Reader) ([][]string, error)
```

- `file`：实现 `io.Reader` 的表单文件句柄。
- 同样支持自动去除 UTF-8 BOM 及 GBK 转 UTF-8。

```go
import (
	"fmt"
	"path/filepath"

	"github.com/YaooGo/common/file"
	"github.com/YaooGo/common/server"
	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func UploadCSVHandler(c *gin.Context) {
	formFile, err := c.FormFile("filename") // 表单字段名为 filename
	if err != nil {
		log.Errorf("receive form file err: %v", err)
		server.RespFail(c, 4000, "上传文件出错："+err.Error())
		return
	}
	if formFile.Size > 10*1024*1024 { // 文件大小校验（10MB）
		server.RespFail(c, 4000, "文件大小不能超过 10MB")
		return
	}
	if filepath.Ext(formFile.Filename) != ".csv" { // 文件类型校验
		server.RespFail(c, 4000, "仅支持 .csv 文件")
		return
	}

	f, err := formFile.Open()
	if err != nil {
		log.Errorf("open form file failed: %v", err)
		server.RespFail(c, 4000, "文件读取失败")
		return
	}
	defer f.Close()

	data, err := file.ReadCsvFromFormfile(f)
	if err != nil {
		server.RespFail(c, 4000, "解析 CSV 失败："+err.Error())
		return
	}
	fmt.Println(data)
	server.RespSuccess(c, data)
}
```

### 3. 生成 / 追加 CSV 文件

```go
func CreateCsv(data [][]string, filepath string) error
```

- `data`：待写入的二维字符串数据。
- `filepath`：目标 CSV 文件路径。若文件不存在则创建并自动写入 UTF-8 BOM 头（避免 Excel 打开中文乱码）；若文件已存在则追加数据。

```go
import (
	"fmt"

	"github.com/YaooGo/common/file"
)

data := [][]string{
	{"列1", "列2", "列3", "列4", "列5"},
	{"值1", "值2", "值3", "值4", "值5"},
}
if err := file.CreateCsv(data, "./output.csv"); err != nil {
	fmt.Println("create csv failed:", err)
}
```

## 三、CSV 流式读写接口

对于大文件，可使用 `*file.File` 按行流式读写（操作完毕务必调用 `Close()` 刷新缓冲并关闭句柄）：

| 函数 / 方法 | 说明 |
| :--- | :--- |
| `CreateCSV(path string) (*File, error)` | 打开或创建 CSV 文件用于写入（新建时自动写入 UTF-8 BOM） |
| `OpenCSV(path string) (*File, error)` | 打开已有 CSV 文件用于读取 |
| `(*File).Write(record []string) error` | 写入单行到缓冲区（需配合 `Flush()` 或 `Close()` 落盘） |
| `(*File).WriteAll(records [][]string) error` | 批量写入多行并自动 `Flush()` |
| `(*File).Flush() error` | 将写入缓冲区刷新到磁盘 |
| `(*File).Read() ([]string, error)` | 逐行读取记录（读到末尾返回 `io.EOF`） |
| `(*File).ReadAll() ([][]string, error)` | 读取全部剩余记录 |
| `(*File).Close() error` | 刷新缓冲区（写模式）并关闭底层文件 |
| `DealCellData(row [][]string) [][]string` | 去除 UTF-8 BOM 并将 GBK 单元格转换为 UTF-8 |
