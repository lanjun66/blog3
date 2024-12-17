// api/user_api/qq_login.go
package user_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/mojocn/base64Captcha"
	"github.com/sirupsen/logrus"
	"server/common/res"
	"server/global"
	"server/models"
	"server/models/enum"
	"server/service/qq_service"
	"server/service/user_service"
	"server/utils/jwts"
)

type QQLoginRequest struct {
	Code string `json:"code" binding:"required"`
}

func (UserApi) QQLoginView(c *gin.Context) {
	var cr QQLoginRequest
	if err := c.ShouldBindJSON(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	info, err := qq_service.GetUserInfo(cr.Code)
	if err != nil {
		res.FailWithError(err, c)
		return
	}
	var user models.User
	err = global.DB.Take(&user, "open_id = ?", info.OpenID).Error
	if err != nil {
		// 创建用户
		uname := base64Captcha.RandText(5, "0123456789")
		user = models.User{
			Username:       fmt.Sprintf("b_%s", uname),
			Nickname:       info.Nickname,
			Avatar:         info.Avatar,
			RegisterSource: enum.RegisterQQSourceType,
			OpenID:         info.OpenID,
			Role:           enum.UserRole,
		}
	}
	err = global.DB.Create(&user).Error
	if err != nil {
		logrus.Errorf("qq登录失败%v", err)
		res.FailWithMsg("qq登录失败", c)
		return
	}
	// 颁发Token
	token, _ := jwts.GetToken(jwts.Claims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
	})
	user_service.NewUserService(user).UserLogin(c)
	res.OkWithData(token, c)
}
