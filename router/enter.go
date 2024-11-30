// router/enter.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/global"
)

func Run() {
	r := gin.Default()
	nr := r.Group("/api")
	SiteRouter(nr)
	addr := global.Config.System.Address()
	r.Run(addr)
}
