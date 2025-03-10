// service/cron_service/sync_article.go
package cron_service

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"server/global"
	"server/models"
	"server/service/redis_service/redis_user"
)

func SyncUser() {
	lookMap := redis_user.GetAllCacheLook()
	var list []models.UserConf
	global.DB.Find(&list)
	for _, model := range list {

		look := lookMap[model.UserID]
		if look == 0 {
			continue
		}
		err := global.DB.Model(&model).Updates(map[string]any{
			"look_count": gorm.Expr("look_count + ?", look),
		}).Error
		if err != nil {
			logrus.Errorf("更新失败:%v", err)
			continue
		}
		logrus.Infof("%s 更新成功", model.UserID)
	}

	redis_user.Clear()
}
