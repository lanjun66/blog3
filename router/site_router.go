// router/site_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
)

func SiteRouter(r *gin.RouterGroup) {
	app := api.APP.SiteApi
	r.GET("site", app.SiteInfoView)
	r.PUT("site", app.SiteUpdateView)
}
