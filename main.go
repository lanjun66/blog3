package main

import (
	"server/core"
	"server/flags"
	"server/global"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	core.InitLogrus()
	// 连接数据库
	global.DB = core.InitDB()
	flags.Run()
}
