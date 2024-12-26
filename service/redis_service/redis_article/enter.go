// service/redis_service/redis_cache/enter.go
package redis_article

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"server/global"
	"server/utils/date"
	"strconv"
)

type articleCacheType string

const (
	articleCacheLook    articleCacheType = "article_look_key"
	articleCacheDigg    articleCacheType = "article_digg_key"
	articleCacheCollect articleCacheType = "article_collect_key"
)

func set(t articleCacheType, articleID uint, increase bool) {
	num, _ := global.Redis.HGet(string(t), strconv.Itoa(int(articleID))).Int()
	if !increase {
		num--
	} else {
		num++
	}
	global.Redis.HSet(string(t), strconv.Itoa(int(articleID)), num)
}

func SetCacheLook(articleID uint, increase bool) {
	set(articleCacheLook, articleID, increase)
}

func SetCacheCollect(articleID uint, increase bool) {
	set(articleCacheDigg, articleID, increase)
}

func SetCacheDigg(articleID uint, increase bool) {
	set(articleCacheCollect, articleID, increase)
}

func get(t articleCacheType, articleID uint) int {
	num, _ := global.Redis.HGet(string(t), strconv.Itoa(int(articleID))).Int()
	return num
}

func GetCacheLook(articleID uint) int {
	return get(articleCacheLook, articleID)
}

func GetCacheDigg(articleID uint) int {
	return get(articleCacheDigg, articleID)
}

func GetCacheCollect(articleID uint) int {
	return get(articleCacheCollect, articleID)
}

func GetAll(t articleCacheType) (mps map[uint]int) {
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
	return GetAll(articleCacheLook)
}

func GetAllCacheDigg() (mps map[uint]int) {
	return GetAll(articleCacheDigg)
}

func GetAllCacheCollect() (mps map[uint]int) {
	return GetAll(articleCacheCollect)
}

func Clear() {
	err := global.Redis.Del("article_look_key", "article_digg_key", "article_collect_key")
	if err != nil {
		logrus.Error(err)
	}
}
func SetUserArticleHistoryCache(articleID uint, userID uint) {
	key := fmt.Sprintf("history_%d", userID)
	field := fmt.Sprintf("%d", articleID)
	endTime := date.GetNowAfter()
	err := global.Redis.HSet(key, field, "").Err()
	if err != nil {
		logrus.Error(err)
		return
	}
	err = global.Redis.ExpireAt(key, endTime).Err()
	if err != nil {
		logrus.Error(err)
		return
	}
}

func GetUserArticleHistoryCache(articleID uint, userID uint) (ok bool) {
	key := fmt.Sprintf("history_%d", userID)
	field := fmt.Sprintf("%d", articleID)
	err := global.Redis.HGet(key, field).Err()
	if err != nil {
		return false
	}
	return true
}
