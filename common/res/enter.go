// common/res/enter.go
package res

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"server/utils/validator"
)

type Code int

const (
	SuccessCode     Code = 0
	FailValidCode   Code = 1001
	FailServiceCode Code = 1002
)

var empty = map[string]any{}

type Response struct {
	Code Code   `json:"code"`
	Data any    `json:"data"`
	Msg  string `json:"msg"`
}

func (C Code) String() string {
	switch C {
	case SuccessCode:
		return "成功"
	case FailValidCode:
		return "参数校验失败"
	case FailServiceCode:
		return "服务异常"
	}
	return ""
}

func (r Response) Json(c *gin.Context) {
	c.JSON(http.StatusOK, r)
}

func Ok(data any, msg string, c *gin.Context) {
	Response{
		Code: SuccessCode,
		Data: data,
		Msg:  msg,
	}.Json(c)
}

func OkWithList(list any, count int, c *gin.Context) {
	Response{
		Code: SuccessCode,
		Data: map[string]any{
			"list":  list,
			"count": count,
		},
		Msg: SuccessCode.String(),
	}.Json(c)
}
func OkWithData(data any, c *gin.Context) {
	Response{
		Code: SuccessCode,
		Data: data,
		Msg:  SuccessCode.String(),
	}.Json(c)
}

func OkWithMsg(msg string, c *gin.Context) {
	Response{
		Code: SuccessCode,
		Data: empty,
		Msg:  msg,
	}.Json(c)
}

func FailWithMsg(msg string, c *gin.Context) {
	Response{
		Code: FailValidCode,
		Data: empty,
		Msg:  msg,
	}.Json(c)
}

func FailWithCode(code Code, c *gin.Context) {
	Response{
		Code: code,
		Data: empty,
		Msg:  code.String(),
	}.Json(c)
}

func FailWithData(data any, msg string, c *gin.Context) {
	Response{
		Code: FailValidCode,
		Data: data,
		Msg:  msg,
	}.Json(c)
}

func FailWithError(err error, c *gin.Context) {
	data, msg := validator.ValidatorError(err)
	FailWithData(data, msg, c)
}
