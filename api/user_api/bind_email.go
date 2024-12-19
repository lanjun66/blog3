// api/user_api/bind_email.go
package user_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/utils/jwts"
)

func (UserApi) BindEmailView(c *gin.Context) {

	if !global.Config.Site.Login.EmailLogin {
		res.FailWithMsg("站点未启用邮箱密码登录", c)
		return
	}
	_email, _ := c.Get("email")
	email := _email.(string)
	user, err := jwts.GetClaims(c).GetUser()
	if err != nil {
		res.FailWithMsg("不存在的用户", c)
		return
	}

	global.DB.Model(&user).Update("email", email)
	res.OkWithMsg("绑定邮箱成功", c)
}
