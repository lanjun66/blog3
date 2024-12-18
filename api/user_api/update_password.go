// api/user_api/update_password.go
package user_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/models/enum"
	"server/utils/jwts"
	"server/utils/pwd"
)

type UpdatePasswordRequest struct {
	OldPwd string `json:"oldPwd" binding:"required"`
	NewPwd string `json:"newPwd" binding:"required"`
}

func (UserApi) UpdatePasswordView(c *gin.Context) {
	var cr UpdatePasswordRequest
	if err := c.ShouldBindJSON(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	claims := jwts.GetClaims(c)
	user, err := claims.GetUser()
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}
	// 邮箱注册，绑定邮箱的
	if !(user.RegisterSource == enum.RegisterEmailSourceType || user.Email != "") {
		res.FailWithMsg("请先绑定邮箱", c)
		return
	}
	// 校验之前密码
	if !pwd.CompareHashAndPassword(user.Password, cr.OldPwd) {
		res.FailWithMsg("旧密码错误", c)
		return
	}
	// 新旧密码不能相同
	if string(cr.OldPwd) == string(cr.NewPwd) {
		res.FailWithMsg("请更换不同密码", c)
		return
	}

	hashPwd, _ := pwd.GenerateFromPassword(cr.NewPwd)

	global.DB.Model(&user).Update("password", hashPwd)
	res.OkWithMsg("旧密码修改成功", c)
}
