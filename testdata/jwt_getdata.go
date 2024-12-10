// testdata/jwt_getdata.go
package main

import (
	"fmt"
	"server/core"
	"server/flags"
	"server/global"
	"server/utils/jwts"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	token, err := jwts.GetToken(jwts.Claims{
		UserID: 1,
		Role:   1,
	})
	fmt.Println(token, err)
	//cls, err := jwts.ParseToken("xx")
	//fmt.Println(cls, err)
}
