// api/site_api/enter.go
package site_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
)

type SiteApi struct {
}

// SiteInfoView 处理一个获取站点信息的接口请求：
// 记录登录成功和失败的日志行为
func (SiteApi) SiteInfoView(c *gin.Context) {
	//log_service.NewLoginSuccess(c, enum.PwdLoginType)
	//log_service.NewLoginFail(c, enum.PwdLoginType, "用户不存在", "lanjun", "123")
	res.OkWithData("xx", c)
	return
}

// SiteUpdateRequest结构体，用于表示站点更新请求的参数。
// Name 字段：
// json:"name"：定义了 JSON 的字段名称为 name。
// binding:"required"：表示该字段是必填项。如果请求体中没有 name 字段，Gin 会进行校验并返回绑定错误。

type SiteUpdateRequest struct {
	Name string `json:"name" binding:"required"`
	Age  int    `json:"age" binding:"required" label:"年龄"`
}

// SiteUpdateView 处理站点更新请求时，提供详细的日志信息，方便调试、排查问题并返回响应。
func (SiteApi) SiteUpdateView(c *gin.Context) {
	//log := log_service.GetLog(c)
	var cr SiteUpdateRequest
	if err := c.ShouldBind(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	//id := log.Save()
	res.OkWithData("更新成功", c)
	return
}
