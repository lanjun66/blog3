// testdata/redis_black.go
package main

import (
	"fmt"
	"server/core"
	"server/flags"
	"server/global"
	"server/service/redis_service/redis_jwt"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	core.InitLogrus()
	global.Redis = core.InitRedis()

	//token, err := jwts.GetToken(jwts.Claims{
	//	UserID: 1,
	//	Role:   1,
	//})
	//fmt.Println(token, err)
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VySUQiOjEsInJvbGUiOjEsInVzZXJuYW1lIjoiIiwiZXhwIjoxNzMzODU0NjU3LCJpc3MiOiJsYW5qdW4ifQ.OrLQDu-e4cmAuAQ-MyrgYGW79ECZp_RYcEZ7UtzDljY"
	redis_jwt.TokenBlack(token, redis_jwt.UserBlackType)
	blk, ok := redis_jwt.HasTokenBlack(token)
	fmt.Println(blk, ok)
}
