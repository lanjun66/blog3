// api/user_api/send_email.go
package user_api

import (
	"github.com/gin-gonic/gin"
	"github.com/mojocn/base64Captcha"
	"github.com/sirupsen/logrus"
	"server/common/res"
	"server/global"
	"server/models"
	"server/service/email_service"
	"server/utils/email_store"
)

type SendEmailRequest struct {
	Type  int8   `json:"type" binding:"oneof=1 2"` // 1 注册 2 重置密码
	Email string `json:"email" binding:"required"`
}
type SendEmailResponse struct {
	EmailID string `json:"emailID"`
}

func (UserApi) SendEmailView(c *gin.Context) {
	var cr SendEmailRequest
	var err error
	if err = c.ShouldBindJSON(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	if !global.Config.Site.Login.EmailLogin {
		res.FailWithMsg("站点未启用邮箱注册", c)
		return
	}
	code := base64Captcha.RandText(4, "0123456789")
	id := base64Captcha.RandomId()
	switch cr.Type {
	case 1:
		// 检查邮箱是否不存在
		var user models.User
		err = global.DB.Take(&user, "email = ?", cr.Email).Error
		if err == nil {
			res.FailWithMsg("该邮箱已经注册", c)
			return
		}
		err = email_service.SendRegisterCode(cr.Email, code)
	case 2:
		err = email_service.SendResetPwdCode(cr.Email, code)
	}
	if err != nil {
		logrus.Errorf("邮件发送失败%v", err)
		res.FailWithMsg("邮件发送失败", c)
		return
	}
	global.EmailVerifyStore.Store(id, email_store.EmailStoreInfo{
		Email: cr.Email,
		Code:  code,
	})
	res.OkWithData(SendEmailResponse{
		EmailID: id,
	}, c)
}
