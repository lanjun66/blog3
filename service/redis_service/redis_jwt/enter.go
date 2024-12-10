// service/redis_service/redis_jwt/enter.go
package redis_jwt

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"server/global"
	"server/utils/jwts"
	"time"
)

type BlackType int8

const (
	UserBlackType   BlackType = iota + 1 // 用户注销登录
	AdminBlackType                       // 管理员让你手动下线
	DeviceBlackType                      // 其他设备踢下线
)

func (b BlackType) String() string {
	return fmt.Sprintf("%d", b)
}

func ParseBlackType(s string) BlackType {
	switch s {
	case "1":
		return UserBlackType
	case "2":
		return AdminBlackType
	case "3":
		return DeviceBlackType
	}
	return UserBlackType
}
func TokenBlack(token string, value BlackType) {
	key := fmt.Sprintf("token_black_%s", token)
	claims, err := jwts.ParseToken(token)
	if err != nil || claims == nil {
		logrus.Errorf("token 解析失败 %v", err)
		return
	}
	second := claims.ExpiresAt - time.Now().Unix()
	_, err = global.Redis.Set(key, value.String(), time.Duration(second)*time.Second).Result()
	if err != nil {
		logrus.Errorf("redis黑名单添加失败 %v", err)
		return
	}
}

func HasTokenBlack(token string) (blk BlackType, ok bool) {
	key := fmt.Sprintf("token_black_%s", token)
	value, err := global.Redis.Get(key).Result()
	if err != nil {
		return
	}
	blk = ParseBlackType(value)
	return blk, true
}
