package server

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
	"reflect"
)

type Server interface {
	Header(key string) string
	GetHeaders() http.Header
	GetContext() context.Context
	Get(key string) (value interface{}, exists bool)
}

type severKey struct{}

type CommonRequest struct {
	ctx *gin.Context
}

func NewContext(ctx context.Context, ginCtx *gin.Context) context.Context {
	return context.WithValue(ctx, severKey{}, &CommonRequest{ctx: ginCtx})
}

func FromContext(ctx context.Context) Server {
	if s, ok := ctx.Value(severKey{}).(Server); ok {
		return s
	}
	return nil
}

func (r *CommonRequest) Get(key string) (value interface{}, exists bool) {
	return r.ctx.Get(key)
}

func (r *CommonRequest) GetHeaders() http.Header {
	if r.ctx.Request == nil {
		return http.Header{}
	}
	return r.ctx.Request.Header.Clone()
}

func (r *CommonRequest) Header(key string) string {
	return r.ctx.GetHeader(key)
}
func (r *CommonRequest) GetContext() context.Context {
	return r.ctx
}

func RespSuccess(c *gin.Context, data interface{}) {
	outdata := map[string]interface{}{
		"code": 200,
		"msg":  "",
		"data": data,
	}
	c.AsciiJSON(http.StatusOK, outdata)
}

func RespFail(c *gin.Context, code int, msg string) {
	outdata := map[string]interface{}{
		"code": code,
		"msg":  msg,
		"data": struct{}{},
	}
	c.AsciiJSON(http.StatusOK, outdata)
}

func RespDownload(c *gin.Context, filename string, data []byte) {
	c.Header("Content-Disposition", "attachment;filename="+filename)
	c.Data(200, "application/octet-stream", data)
}

func BindStruct(src, dst interface{}) error {
	if src == nil || dst == nil {
		return errors.New("copy struct invalid arguments")
	}
	srcValue := reflect.ValueOf(src)
	dstValue := reflect.ValueOf(dst)
	if srcValue.Kind() != reflect.Struct || dstValue.Kind() != reflect.Ptr || dstValue.IsNil() || dstValue.Elem().Kind() != reflect.Struct {
		return errors.New("copy struct invalid arguments")
	}
	bindStructRecursive(srcValue, dstValue.Elem())
	return nil
}

func bindStructRecursive(srcValue, dstValue reflect.Value) {
	for i := 0; i < srcValue.NumField(); i++ {
		srcField := srcValue.Field(i)
		dstField := dstValue.FieldByName(srcValue.Type().Field(i).Name)
		if !dstField.IsValid() || !dstField.CanSet() {
			continue
		}
		if srcField.Type().AssignableTo(dstField.Type()) {
			dstField.Set(srcField)
			continue
		}
		if srcField.Kind() == reflect.Struct && dstField.Kind() == reflect.Struct {
			bindStructRecursive(srcField, dstField)
		}
	}
}
