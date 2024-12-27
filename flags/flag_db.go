package flags

import (
	"github.com/sirupsen/logrus"
	"server/global"
	"server/models"
)

// FlagDB 进行数据库迁移
func FlagDB() {
	err := global.DB.AutoMigrate(
		&models.User{},
		&models.UserConf{},
		&models.Article{},
		&models.ArticleDigg{},
		&models.Category{},
		&models.Collect{},
		&models.UserArticleCollect{},
		&models.UserTopArticle{},
		&models.UserArticleWatchHistory{},
		&models.Comment{},
		&models.Banner{},
		&models.Log{},
		&models.UserLogin{},
		&models.GlobalNotification{},
		&models.Image{},
		&models.CommentDigg{},
	)
	if err != nil {
		logrus.Errorf("数据库迁移失败 %v", err)
		return
	}
	logrus.Infof("数据库迁移成功")
}
