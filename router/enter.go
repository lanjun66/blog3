// router/enter.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/global"
	"server/middleware"
)

func Run() {
	r := gin.Default()
	nr := r.Group("/api")
	// 使用中间件
	nr.Use(middleware.LogMiddleware)
	SiteRouter(nr)
	addr := global.Config.System.Address()
	r.Run(addr)
}
