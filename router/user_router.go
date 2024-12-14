// router/user_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
)

func UserRouter(r *gin.RouterGroup) {
	app := api.APP.UserApi
	r.POST("user/send_email", app.SendEmailView)

}
