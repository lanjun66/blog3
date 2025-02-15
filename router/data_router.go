// router/site_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/middleware"
)

func DataRouter(r *gin.RouterGroup) {
	app := api.APP.DataApi
	r.GET("data/sum", middleware.AdminMiddleware, app.SumView)
	r.GET("data/article", middleware.AdminMiddleware, app.ArticleDataView)
}
