// api/user_api/register_email.go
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
	"server/service/user_service"
	"server/utils/email_store"
	"server/utils/jwts"
	"server/utils/pwd"
)

type RegisterEmailRequest struct {
	EmailID   string `json:"emailID" binding:"required"`
	EmailCode string `json:"emailCode" binding:"required"`
	Pwd       string `json:"pwd" binding:"required"`
}

type RegisterEmailResponse struct {
}

func (UserApi) RegisterEmailView(c *gin.Context) {
	var cr RegisterEmailRequest
	if err := c.ShouldBindJSON(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	value, ok := global.EmailVerifyStore.Load(cr.EmailID)
	if !ok {
		res.FailWithMsg("邮箱验证失败", c)
		return
	}
	info, ok := value.(email_store.EmailStoreInfo)
	if !ok {
		res.FailWithMsg("邮箱验证失败", c)
		return
	}
	if info.Code != cr.EmailCode {
		global.EmailVerifyStore.Delete(cr.EmailID)
		res.FailWithMsg("邮箱验证失败", c)
		return
	}
	if !global.Config.Site.Login.EmailLogin {
		res.FailWithMsg("站点未启用邮箱密码登录", c)
		return
	}
	// 创建用户
	uname := base64Captcha.RandText(5, "0123456789")
	hashPwd, _ := pwd.GenerateFromPassword(cr.Pwd)
	var user = models.User{
		Username:       fmt.Sprint("b_%s", uname),
		Nickname:       "邮箱用户",
		Password:       hashPwd,
		Avatar:         "",
		RegisterSource: enum.RegisterEmailSourceType,
		Email:          info.Email,
		Role:           enum.UserRole,
	}
	err := global.DB.Create(&user).Error
	if err != nil {
		res.FailWithMsg("邮箱注册失败", c)
		logrus.Errorf("创建用户失败%v", err)
		return
	}
	// 颁发token
	token, err := jwts.GetToken(jwts.Claims{
		Username: user.Username,
		UserID:   user.ID,
		Role:     user.Role,
	})
	if err != nil {
		res.FailWithMsg("邮箱登录失败", c)
		return
	}
	user_service.NewUserService(user).UserLogin(c)
	res.OkWithData(token, c)
}
