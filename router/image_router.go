// router/image_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/api/image_api"
	"server/middleware"
)

func ImageRouter(r *gin.RouterGroup) {
	app := api.APP.ImageApi
	r.POST("images", middleware.AuthMiddleware, app.ImageUploadView)
	r.POST("images/qiniu", middleware.AuthMiddleware, app.QiNiuGenToken)
	r.POST("images/transfer/deposit", middleware.AuthMiddleware, middleware.BindJsonMiddleware[image_api.TransferDepositRequest], app.TransferDepositView)
	r.GET("images", middleware.AdminMiddleware, app.ImageListView)
	r.DELETE("images", middleware.AdminMiddleware, app.ImageRemoveView)
}
