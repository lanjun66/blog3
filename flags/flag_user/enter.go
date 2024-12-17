// flags/flag_user/enter.go
package flag_user

import (
	"fmt"
	"github.com/mojocn/base64Captcha"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/ssh/terminal"
	"os"
	"server/global"
	"server/models"
	"server/models/enum"
	"server/utils/pwd"
)

type FlagUser struct {
}

func (FlagUser) Create() {
	var role enum.RoleType
	fmt.Println("选择角色  1超级管理员  2普通用户  3访客")
	_, err := fmt.Scan(&role)
	if err != nil {
		logrus.Errorf("输入错误%v", err)
		return
	}
	if !(role == 1 || role == 2 || role == 3) {
		logrus.Errorf("输入角色错误%v", err)
		return
	}
	var username string
	fmt.Println("请输入用户名：")
	fmt.Scan(&username)
	// 检查用户名是否存在
	var model models.User
	err = global.DB.Take(&model, "username=?", username).Error
	if err == nil {
		logrus.Errorf("用户名已存在")
		return
	}
	fmt.Println("请输入密码")
	password, err := terminal.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Println("读取密码错误：", err)
		return
	}
	fmt.Println("请再次输入密码")
	repassword, err := terminal.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Println("读取密码错误：", err)
		return
	}
	if string(password) != string(repassword) {
		fmt.Println("两次密码不一致")
		return
	}
	hashPwd, _ := pwd.GenerateFromPassword(string(password))
	uname := base64Captcha.RandText(5, "0123456789")
	// 创建用户
	err = global.DB.Create(&models.User{
		Username:       username,
		Password:       hashPwd,
		Role:           role,
		Nickname:       fmt.Sprintf("用户%s", uname),
		RegisterSource: enum.RegisterTerminalSourceType,
	}).Error
	if err != nil {
		fmt.Println("创建用户失败:", err)
		return
	}
	logrus.Infof("创建用户成功")
}
