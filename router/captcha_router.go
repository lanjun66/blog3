// router/captcha_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
)

func CaptchaRouter(r *gin.RouterGroup) {
	app := api.APP.CaptchaApi
	r.GET("captcha", app.CaptchaView)

}
