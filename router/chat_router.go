// router/chat_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/api/chat_api"
	"server/middleware"
)

func ChatRouter(r *gin.RouterGroup) {
	app := api.APP.ChatApi
	r.GET("chat", middleware.AuthMiddleware, middleware.BindQueryMiddleware[chat_api.ChatListRequest], app.ChatListView)
}
