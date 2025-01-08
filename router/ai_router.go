// router/ai_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/api/ai_api"
	"server/middleware"
)

func AiRouter(r *gin.RouterGroup) {
	app := api.APP.AiApi
	r.POST("ai/analysis", middleware.AuthMiddleware, middleware.BindJsonMiddleware[ai_api.ArticleAnalysisRequest], app.ArticleAnalysisView)
	r.POST("ai/article", middleware.AuthMiddleware, middleware.BindJsonMiddleware[ai_api.ArticleAiRequest], app.ArticleAiView)

}
