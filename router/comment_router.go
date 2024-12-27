// router/comment_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/api/comment_api"
	"server/middleware"
	"server/models"
)

func CommentRouter(r *gin.RouterGroup) {
	app := api.APP.CommentApi
	r.POST("comment", middleware.AuthMiddleware, middleware.BindJsonMiddleware[comment_api.CommentCreateRequest], app.CommentCreateView)
	r.GET("comment/tree/:id", middleware.BindUriMiddleware[models.IDRequest], app.CommentTreeView)
	r.GET("comment", middleware.AuthMiddleware, middleware.BindQueryMiddleware[comment_api.CommentListRequest], app.CommentListView)
	r.DELETE("comment/:id", middleware.AuthMiddleware, middleware.BindUriMiddleware[models.IDRequest], app.CommentRemoveApi)
	r.GET("comment/digg/:id", middleware.AuthMiddleware, middleware.BindUriMiddleware[models.IDRequest], app.CommentDiggView)
}
