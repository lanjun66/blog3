// middleware/captcha_middleware.go
package middleware

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"io/ioutil"
	"server/common/res"
	"server/global"
)

type CaptchaMiddlewareRequest struct {
	CaptchaID   string `json:"captchaID" binding:"required"`
	CaptchaCode string `json:"captchaCode" binding:"required"`
}

func CaptchaMiddleware(c *gin.Context) {
	if !global.Config.Site.Login.Captcha {
		return
	}
	body, err := c.GetRawData()
	if err != nil {
		res.FailWithMsg("获取请求体错误", c)
		c.Abort()
		return
	}
	c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(body))
	var cr CaptchaMiddlewareRequest
	if err = c.ShouldBindJSON(&cr); err != nil {
		res.FailWithMsg("图形验证失败", c)
		c.Abort()
		return
	}
	if !global.CaptchaStore.Verify(cr.CaptchaID, cr.CaptchaCode, true) {
		res.FailWithMsg("验证码错误", c)
		c.Abort()
		return
	}
	c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(body))
}
