// testdata/email.go
package main

import (
	"server/core"
	"server/flags"
	"server/global"
	"server/service/email_service"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	core.InitLogrus()
	email_service.SendRegisterCode("1966914995@qq.com", "1564")
}
