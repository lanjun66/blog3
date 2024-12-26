// router/comment_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/api/comment_api"
	"server/middleware"
)

func CommentRouter(r *gin.RouterGroup) {
	app := api.APP.CommentApi
	r.POST("comment", middleware.AuthMiddleware, middleware.BindJsonMiddleware[comment_api.CommentCreateRequest], app.CommentCreateView)
}
