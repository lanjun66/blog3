// testdata/runtime_log_data.go
package main

import (
	"server/core"
	"server/flags"
	"server/global"
	"server/models/enum"
	"server/service/log_service"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	core.InitLogrus()
	// 连接数据库
	global.DB = core.InitDB()

	log := log_service.NewRuntimeLog("同步文章数据", log_service.RuntimeDataHour)
	log.SetItem("文章1", 111, enum.LogInfoLevel)
	log.Save()
	log.SetItem("文章2", 222, enum.LogInfoLevel)
	log.Save()
}
