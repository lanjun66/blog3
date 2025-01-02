// testdata/userRelationShip.go
package main

import (
	"server/core"
	"server/flags"
	"server/global"
	"server/service/chat_service"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	core.InitLogrus()
	// 连接数据库
	global.DB = core.InitDB()
	//fmt.Println(models.CalUserRelationShip(1, 4))
	//fmt.Println(models.CalUserPatchRelationShip(1, []uint{2, 3, 4}))
	chat_service.ToTextChat(1, 2, "你好")
	chat_service.ToTextChat(2, 1, "hello")
	chat_service.ToImageChat(1, 2, "fsdfsfff")
	chat_service.ToImageChat(1, 2, "fff")
}
