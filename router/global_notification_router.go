// router/global_notification_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/api/global_notification_api"
	"server/middleware"
	"server/models"
)

func GlobalNotificationRouter(r *gin.RouterGroup) {
	app := api.APP.GlobalNotificationApi
	r.POST("global_notification", middleware.AdminMiddleware, middleware.BindJsonMiddleware[global_notification_api.CreateRequest], app.CreateView)
	r.GET("global_notification", middleware.AuthMiddleware, middleware.BindQueryMiddleware[global_notification_api.ListRequest], app.ListView)
	r.DELETE("global_notification", middleware.AdminMiddleware, middleware.BindJsonMiddleware[models.RemoveRequest], app.RemoveAdminView)
	r.POST("global_notification/user", middleware.AuthMiddleware, middleware.BindJsonMiddleware[global_notification_api.UserMsgActionRequest], app.UserMsgActionView)
}
