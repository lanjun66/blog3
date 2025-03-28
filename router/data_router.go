// router/site_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/api/data_api"
	"server/middleware"
)

func DataRouter(r *gin.RouterGroup) {
	app := api.APP.DataApi
	r.GET("data/sum", middleware.AdminMiddleware, app.SumView)
	r.GET("data/article/year", middleware.AdminMiddleware, app.ArticleYearDataView)
	r.GET("data/computer", middleware.AdminMiddleware, middleware.CacheMiddleware(middleware.NewDataCacheOption()), app.ComputerDataView)
	r.GET("data/growth", middleware.AdminMiddleware, middleware.BindQueryMiddleware[data_api.GrowthDataRequest], app.GrowthDataView)
}
