// testdata/redis_black.go
package main

import (
	"fmt"
	"server/core"
	"server/flags"
	"server/global"
	"server/service/redis_service/redis_jwt"
	"server/utils/jwts"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	core.InitLogrus()
	global.Redis = core.InitRedis()

	token, err := jwts.GetToken(jwts.Claims{
		UserID: 2,
		Role:   1,
	})
	fmt.Println(token, err)
	redis_jwt.TokenBlack(token, redis_jwt.UserBlackType)
	blk, ok := redis_jwt.HasTokenBlack(token)
	fmt.Println(blk, ok)
}
