// testdata/qiniu_data.go
package main

import (
	"fmt"
	"server/core"
	"server/flags"
	"server/global"
	"server/service/qiniu_service"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	core.InitLogrus()
	//url, err := SendFile("upload/image/班徽.png")
	//fmt.Println(url, err)
	//file, _ := os.Open("upload/image/班徽.png")
	//url, err := SendReader(file)
	//fmt.Println(url, err)
	fmt.Println(qiniu_service.GenToken())

}
