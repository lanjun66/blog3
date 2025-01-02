// testdata/find_id_map.go
package main

import (
	"fmt"
	"server/common"
	"server/core"
	"server/flags"
	"server/global"
	"server/models"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	core.InitLogrus()
	// 连接数据库
	global.DB = core.InitDB()
	//mps := common.ScanMap(models.User{}, common.ScanOptions{
	//	Where: global.DB.Where("id in (1)"),
	//})
	mps := common.ScanMapV2(models.Chat{}, common.ScanOptions{
		Where: global.DB.Where("id in (1,2,3,4)"),
	})
	fmt.Println(mps)
}
