// testdata/ai.go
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
	//msg, err := ai_service.Chat("rrr")
	//fmt.Println(msg, err)
	//msgChan, err := ai_service.ChatStream("关于哈德基督教的文章")
	//if err != nil {
	//	fmt.Println(err)
	//	return
	//}
	//for s := range msgChan {
	//	fmt.Printf(s)
	//}
}
