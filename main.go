package main

import (
	"server/core"
	"server/flags"
	"server/global"
	"server/router"
	"server/service/cron_service"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	core.InitLogrus()
	// 连接数据库
	global.DB = core.InitDB()
	global.Redis = core.InitRedis()
	global.ESClient = core.EsConnect()
	flags.Run()
	core.InitMysqlES()
	// 定时任务
	cron_service.Cron()
	// 启动路由
	router.Run()
}
