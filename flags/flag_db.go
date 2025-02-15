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
		&models.Message{},                // 站内信表
		&models.UserMessageConf{},        //用户消息配置表
		&models.UserGlobalNotification{}, //用户全局消息表
		&models.UserFocus{},              //好友关系表
		&models.Chat{},                   // 对话表
		&models.UserChatAction{},         // 用户操作对话表
		&models.TextModel{},              // 全文搜索表
		&models.SiteFlow{},               //网站流量表
	)
	if err != nil {
		logrus.Errorf("数据库迁移失败 %v", err)
		return
	}
	logrus.Infof("数据库迁移成功")
}
