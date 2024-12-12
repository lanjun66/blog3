// router/image_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/middleware"
)

func ImageRouter(r *gin.RouterGroup) {
	app := api.APP.ImageApi
	r.POST("images", middleware.AuthMiddleware, app.ImageUploadView)
}
