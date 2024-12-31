// router/focus_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/api/focus_api"
	"server/middleware"
)

func FocusRouter(r *gin.RouterGroup) {
	app := api.APP.FocusApi
	r.POST("focus", middleware.AuthMiddleware, middleware.BindJsonMiddleware[focus_api.FocusUserRequest], app.FocusUserView)
	r.DELETE("focus", middleware.AuthMiddleware, middleware.BindJsonMiddleware[focus_api.FocusUserRequest], app.UnFocusUserView)
	r.GET("focus/my_focus", middleware.BindQueryMiddleware[focus_api.FocusUserListRequest], app.FocusUserListView)
	r.GET("focus/my_fans", middleware.BindQueryMiddleware[focus_api.FocusUserListRequest], app.FansUserListView)

}
