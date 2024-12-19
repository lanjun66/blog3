// api/user_api/reset_pwd.go
package user_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/models"
	"server/models/enum"
	"server/utils/pwd"
)

type ResetEmailRequest struct {
	Pwd string `json:"pwd" binding:"required"`
}

func (UserApi) ResetEmailView(c *gin.Context) {
	var cr ResetEmailRequest
	if err := c.ShouldBindJSON(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}

	if !global.Config.Site.Login.EmailLogin {
		res.FailWithMsg("站点未启用邮箱密码登录", c)
		return
	}
	_email, _ := c.Get("email")
	email := _email.(string)
	var user models.User
	err := global.DB.Take(&user, "email = ?", email).Error
	if err != nil {
		res.FailWithMsg("不存在的用户", c)
		return
	}
	// 必须是邮箱注册
	if user.RegisterSource != enum.RegisterEmailSourceType {
		res.FailWithMsg("非邮箱注册用户,不能重置密码", c)
		return
	}
	hashPwd, _ := pwd.GenerateFromPassword(cr.Pwd)
	global.DB.Model(&user).Update("password", hashPwd)
	res.OkWithMsg("重置密码成功", c)
}
