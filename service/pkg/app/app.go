package app

import (
	"net/http"
	"reflect"

	"gin-web.github.com/pkg/errcode"
	"github.com/gin-gonic/gin"
)

type Response struct {
	Ctx *gin.Context
}

type Pager struct {
	Page      int
	PageSize  int
	TotalRows int
}

func NewResponse(ctx *gin.Context) *Response {
	return &Response{Ctx: ctx}
}

func (r *Response) ToResponse(data interface{}) {
	if data == nil {
		data = gin.H{}
	}
	r.Ctx.JSON(http.StatusOK, data)
}

func (r *Response) ToResponseList(list interface{}, totalRows int) {
	// nil 切片经 JSON 序列化会输出 null，统一转成空数组 []，避免前端按数组遍历时报错
	if list == nil {
		list = []interface{}{}
	} else if v := reflect.ValueOf(list); v.Kind() == reflect.Slice && v.IsNil() {
		list = reflect.MakeSlice(v.Type(), 0, 0).Interface()
	}
	r.Ctx.JSON(http.StatusOK, gin.H{
		"list": list,
		"pager": Pager{
			Page:      GetPage(r.Ctx),
			PageSize:  GetPageSize(r.Ctx),
			TotalRows: totalRows,
		},
	})
}

func (r *Response) ToErrorResponse(err *errcode.Error) {
	response := gin.H{"code": err.Code(), "msg": err.Msg()}
	details := err.Details()
	if len(details) > 0 {
		response["details"] = details
	}
	r.Ctx.JSON(err.StatusCode(), response) // 由错误类型决定 HTTP 状态码
}
