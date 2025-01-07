// testdata/ai.go
package main

import (
	"fmt"
	"server/core"
	"server/flags"
	"server/global"
	"server/service/ai_service"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	core.InitLogrus()
	msg, err := ai_service.Chat("rrr")
	fmt.Println(msg, err)
	//msgChan, err := ai_service.ChatStream("做下自我介绍")
	//if err != nil {
	//	fmt.Println(err)
	//	return
	//}
	//for s := range msgChan {
	//	fmt.Println(s)
	//}
}
