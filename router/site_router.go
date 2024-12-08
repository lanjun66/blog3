// router/site_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
)

func SiteRouter(r *gin.RouterGroup) {
	app := api.APP.SiteApi
	r.GET("site", app.SiteInfoView)   // 处理 GET 请求，查看站点信息
	r.PUT("site", app.SiteUpdateView) // 处理 PUT 请求，更新站点信息
}
