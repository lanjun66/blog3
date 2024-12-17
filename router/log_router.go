// router/log_router.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/api"
	"server/middleware"
)

func LogRouter(lr *gin.RouterGroup) {
	app := api.APP.LogApi
	r := lr.Group("").Use(middleware.AdminMiddleware)
	r.GET("logs", app.LogListView)
	r.GET("logs/:id", app.LogReadView)
	r.DELETE("logs", app.LogRemoveView)
}
