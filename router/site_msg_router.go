// router/site_msg_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/api/site_msg_api"
	"server/middleware"
)

func SiteMsgRouter(r *gin.RouterGroup) {
	app := api.APP.SiteMsgApi
	r.GET("site_msg", middleware.AuthMiddleware, middleware.BindQueryMiddleware[site_msg_api.SiteMsgListRequest], app.SiteMsgListView)
	r.POST("site_msg", middleware.AuthMiddleware, middleware.BindJsonMiddleware[site_msg_api.SiteMsgReadRequest], app.SiteMsgReadView)
	r.DELETE("site_msg", middleware.AuthMiddleware, middleware.BindJsonMiddleware[site_msg_api.SiteMsgRemoveRequest], app.SiteMsgRemoveView)
	r.GET("site_msg/conf", middleware.AuthMiddleware, app.UserSiteMessageConfView)
	r.PUT("site_msg/conf", middleware.AuthMiddleware, middleware.BindJsonMiddleware[site_msg_api.UserMessageUpdateRequest], app.UserSiteMessageConfUpdateView)

	r.GET("site_msg/user", middleware.AuthMiddleware, app.UserMsgView)

}
