// router/enter.go
package router

import (
	"github.com/gin-gonic/gin"
	"server/global"
	"server/middleware"
)

func Run() {
	gin.SetMode(global.Config.System.GinMode)
	r := gin.Default()
	r.Static("/upload", "upload")
	nr := r.Group("/api")
	// 使用中间件
	nr.Use(middleware.LogMiddleware).Use(middleware.Cors())
	SiteRouter(nr)
	LogRouter(nr)
	ImageRouter(nr)
	BannerRouter(nr)
	CaptchaRouter(nr)
	UserRouter(nr)
	ArticleRouter(nr)
	CommentRouter(nr)
	SiteMsgRouter(nr)
	GlobalNotificationRouter(nr)
	FocusRouter(nr)
	ChatRouter(nr)
	SearchRouter(nr)
	AiRouter(nr)
	DataRouter(nr)
	addr := global.Config.System.Address()
	r.Run(addr)
}
