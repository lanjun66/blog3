// router/search_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/api/search_api"
	"server/common"
	"server/middleware"
)

func SearchRouter(r *gin.RouterGroup) {
	app := api.APP.SearchApi
	r.GET("search/article", middleware.BindQueryMiddleware[search_api.ArticleSearchRequest], app.ArticleSearchView)
	r.GET("search/tags", middleware.BindQueryMiddleware[common.PageInfo], app.TagAggView)
	r.GET("search/text", middleware.BindQueryMiddleware[search_api.TextSearchRequest], app.TextSearchView)
}
