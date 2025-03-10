// service/redis_service/redis_cache/enter.go
package redis_user

import (
	"github.com/sirupsen/logrus"
	"server/global"
	"strconv"
)

type userCacheType string

const (
	userCacheLook userCacheType = "user_look_key"
)

func set(t userCacheType, userID uint, n int) {
	num, _ := global.Redis.HGet(string(t), strconv.Itoa(int(userID))).Int()
	num += n
	global.Redis.HSet(string(t), strconv.Itoa(int(userID)), num)
}

func SetCacheLook(userID uint, increase bool) {
	n := 1
	if !increase {
		n = -1
	}
	set(userCacheLook, userID, n)
}

func get(t userCacheType, userID uint) int {
	num, _ := global.Redis.HGet(string(t), strconv.Itoa(int(userID))).Int()
	return num
}

func GetCacheLook(userID uint) int {
	return get(userCacheLook, userID)
}

func GetAll(t userCacheType) (mps map[uint]int) {
	res, err := global.Redis.HGetAll(string(t)).Result()
	if err != nil {
		return
	}
	mps = make(map[uint]int)
	for key, value := range res {
		k, _ := strconv.Atoi(key)
		v, _ := strconv.Atoi(value)
		mps[uint(k)] = v
	}
	return
}

func GetAllCacheLook() (mps map[uint]int) {
	return GetAll(userCacheLook)
}

func Clear() {
	err := global.Redis.Del("user_look_key").Err()
	if err != nil {
		logrus.Error(err)
	}
}
