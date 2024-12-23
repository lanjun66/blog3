// router/banner_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/middleware"
)

func BannerRouter(r *gin.RouterGroup) {
	app := api.APP.BannerApi
	r.GET("banner", app.BannerCreateList)
	r.POST("banner", middleware.AdminMiddleware, app.BannerCreateView)
	r.PUT("banner/:id", middleware.AdminMiddleware, app.BannerUpdateList)
	r.DELETE("banner", middleware.AdminMiddleware, app.BannerRemoveList)
}
