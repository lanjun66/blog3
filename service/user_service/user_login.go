// service/user_service/user_login.go
package user_service

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"server/core"
	"server/global"
	"server/models"
)

func (u UserService) UserLogin(c *gin.Context) {
	ip := c.ClientIP()
	addr := core.GetIpAddr(ip)
	ua := c.GetHeader("User-Agent")
	err := global.DB.Create(&models.UserLogin{
		UserID: u.user.ID,
		IP:     ip,
		Addr:   addr,
		UA:     ua,
	}).Error
	if err != nil {
		logrus.Errorf("用户登录日志写入失败 %v", err)
	}
}
