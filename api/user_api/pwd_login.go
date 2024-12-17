// api/user_api/pwd_login.go
package user_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/models"
	"server/service/user_service"
	"server/utils/jwts"
	"server/utils/pwd"
)

type PwdLoginRequest struct {
	Val      string `json:"val" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (UserApi) PwdLogin(c *gin.Context) {
	var cr PwdLoginRequest
	if err := c.ShouldBindJSON(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	if !global.Config.Site.Login.UserPwdLogin {
		res.FailWithMsg("站点未启用密码登录", c)
		return
	}
	var user models.User
	err := global.DB.Take(&user, "(username = ? or email = ?) and password <> '' ",
		cr.Val, cr.Val).Error
	if err != nil {
		res.FailWithMsg("用户名密码错误", c)
		return
	}
	if !pwd.CompareHashAndPassword(user.Password, cr.Password) {
		res.FailWithMsg("用户名密码错误", c)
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
