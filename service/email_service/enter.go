// service/email_service/enter.go
package email_service

import (
	"fmt"
	"github.com/jordan-wright/email"
	"net/smtp"
	"server/global"
	"strings"
)

// SendRegisterCode注册账号
func SendRegisterCode(to string, code string) error {
	em := global.Config.Email
	subject := fmt.Sprintf("【%s】账号注册", em.SendNickName)
	text := fmt.Sprintf("您正在进行账号注册操作，这是您的验证码%s,十分钟内有效", code)
	return SendEmail(to, subject, text)
}

// SendResetPwdCode 重置密码
func SendResetPwdCode(to string, code string) error {
	em := global.Config.Email
	subject := fmt.Sprintf("【%s】重置密码", em.SendNickName)
	text := fmt.Sprintf("您正在进行账号重置密码操作，这是您的验证码%s,十分钟内有效", code)
	return SendEmail(to, subject, text)
}

// SendBindEmailCode 绑定邮箱
func SendBindEmailCode(to string, code string) error {
	em := global.Config.Email
	subject := fmt.Sprintf("【%s】绑定邮箱", em.SendNickName)
	text := fmt.Sprintf("您正在进行账号邮箱绑定操作，这是您的验证码%s,十分钟内有效", code)
	return SendEmail(to, subject, text)
}

func SendEmail(to, subject, text string) (err error) {
	em := global.Config.Email
	e := email.NewEmail()
	e.From = fmt.Sprintf("%s <%s>", em.SendNickName, em.SendEmail)
	e.To = []string{to}
	e.Subject = subject
	e.Text = []byte(text)
	err = e.Send(fmt.Sprintf("%s:%d", em.Domain, em.Port), smtp.PlainAuth("", em.SendEmail, em.AuthCode, em.Domain))
	if err != nil && !strings.Contains(err.Error(), "short response:") {
		return
	}
	return nil
}
