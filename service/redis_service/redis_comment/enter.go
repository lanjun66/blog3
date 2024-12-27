// service/redis_service/redis_comment/enter.go
package redis_comment

import (
	"github.com/sirupsen/logrus"
	"server/global"
	"strconv"
)

type commentCacheType string

const (
	commentCacheApply commentCacheType = "comment_apply_key"
	commentCacheDigg  commentCacheType = "comment_digg_key"
)

func set(t commentCacheType, commentID uint, n int) {
	num, _ := global.Redis.HGet(string(t), strconv.Itoa(int(commentID))).Int()
	num += n
	global.Redis.HSet(string(t), strconv.Itoa(int(commentID)), num)
}

func SetCacheApply(commentID uint, n int) {
	set(commentCacheApply, commentID, n)
}
func SetCacheDigg(commentID uint, n int) {
	set(commentCacheDigg, commentID, n)
}
func get(t commentCacheType, commentID uint) int {
	num, _ := global.Redis.HGet(string(t), strconv.Itoa(int(commentID))).Int()
	return num
}

func GetAll(t commentCacheType) (mps map[uint]int) {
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

func GetCacheApply(commentID uint) int {
	return get(commentCacheApply, commentID)
}
func GetCacheDigg(commentID uint) int {
	return get(commentCacheDigg, commentID)
}
func GetAllCacheApply() (mps map[uint]int) {
	return GetAll(commentCacheApply)
}
func GetAllCacheDigg() (mps map[uint]int) {
	return GetAll(commentCacheDigg)
}
func Clear() {
	err := global.Redis.Del("comment_apply_key", "comment_digg_key")
	if err != nil {
		logrus.Error(err)
	}
}
