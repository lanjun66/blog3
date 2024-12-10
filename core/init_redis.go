// core/init_redis.go
package core

import (
	"github.com/go-redis/redis"
	"github.com/sirupsen/logrus"
	"server/global"
)

func InitRedis() *redis.Client {
	r := global.Config.Redis
	redisDB := redis.NewClient(&redis.Options{
		Addr:     r.Addr,
		Password: r.Password,
		DB:       r.DB,
	})
	_, err := redisDB.Ping().Result()
	if err != nil {
		logrus.Fatalf("redis 链接失败 %v", err)
	}
	logrus.Info("redis链接成功")
	return redisDB
}
