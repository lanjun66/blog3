// service/log_service/login_service.go
package log_service

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/core"
	"server/global"
	"server/models"
	"server/models/enum"
)

// NewLoginSuccess 登录成功日志记录
func NewLoginSuccess(c *gin.Context, loginType enum.LoginType) {
	// 获取用户ip 地址
	ip := c.ClientIP()
	addr := core.GetIpAddr(ip)
	token := c.GetHeader("token")
	fmt.Println(token)
	// Todo:通过JWT 获取用户id
	userID := uint(1)
	userName := ""
	global.DB.Create(&models.Log{
		LogType:     enum.LoginLogType,
		Title:       "用户登录成功",
		Content:     "",
		UserID:      userID,
		IP:          ip,
		Addr:        addr,
		LoginStatus: true,
		Username:    userName,
		Password:    "",
		LoginType:   loginType,
	})
}

// NewLoginFail 登录失败日志记录
func NewLoginFail(c *gin.Context, loginType enum.LoginType, msg, userName, password string) {
	// 获取用户ip 地址
	ip := c.ClientIP()
	addr := core.GetIpAddr(ip)
	global.DB.Create(&models.Log{
		LogType:     enum.LoginLogType,
		Title:       "用户登录失败",
		Content:     msg,
		IP:          ip,
		Addr:        addr,
		LoginStatus: false,
		Username:    userName,
		Password:    password,
		LoginType:   loginType,
	})
}
