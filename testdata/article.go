// testdata/article.go
package main

import (
	"fmt"
	"server/core"
	"server/flags"
	"server/global"
	"server/models"
	"server/models/ctype"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	core.InitLogrus()
	// 连接数据库
	global.DB = core.InitDB()

	err := global.DB.Create(&models.Article{
		Title: "xixiix",
		Tags:  ctype.List{"python", "go"},
	}).Error
	fmt.Println(err)

	var list1 []models.Article
	global.DB.Find(&list1)
	fmt.Println(list1)
}
