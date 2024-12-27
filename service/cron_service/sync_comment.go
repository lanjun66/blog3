// service/cron_service/sync_comment.go
package cron_service

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"server/global"
	"server/models"
	"server/service/redis_service/redis_comment"
)

func SyncComment() {
	ApplyMap := redis_comment.GetAllCacheApply()
	DiggMap := redis_comment.GetAllCacheDigg()
	var list []models.Comment
	global.DB.Find(&list)
	for _, model := range list {
		apply := ApplyMap[model.ID]
		digg := DiggMap[model.ID]
		if apply == 0 || digg == 0 {
			continue
		}
		err := global.DB.Model(&model).Updates(map[string]any{
			"apply_count": gorm.Expr("apply_count + ?", apply),
			"digg_count":  gorm.Expr("digg_count + ?", digg),
		}).Error
		if err != nil {
			logrus.Errorf("更新失败:%v", err)
			continue
		}
		logrus.Infof("评论ID %d 更新成功", model.ID)
	}

	redis_comment.Clear()
}
