// service/message_service/enter.go
package message_service

import (
	"github.com/sirupsen/logrus"
	"server/global"
	"server/models"
	"server/models/enum"
)

// InsertCommentMessage 插入一条评论消息
func InsertCommentMessage(model models.Comment) {
	// TODO :回复评论和自己是同一个人，需要通知吗
	global.DB.Preload("User").Preload("Article").Take(&model)
	err := global.DB.Create(&models.Message{
		Type:               enum.ApplyMessageType,
		RevUserID:          model.Article.UserID,
		ActionUserID:       model.UserID,
		ActionUserNickname: model.User.Nickname,
		ActionUserAvatar:   model.User.Avatar,
		Content:            model.Article.Content,
		ArticleID:          model.ArticleID,
		ArticleTitle:       model.Article.Title,
		CommentID:          model.ID,
	}).Error
	if err != nil {
		logrus.Error(err)
	}
}

// InsertApplyMessage 插入一条评论回复消息
func InsertApplyMessage(model models.Comment) {
	global.DB.Preload("ParentModel").Preload("User").Preload("Article").Take(&model)
	err := global.DB.Create(&models.Message{
		Type:               enum.CommentMessageType,
		RevUserID:          model.ParentModel.UserID,
		ActionUserID:       model.UserID,
		ActionUserNickname: model.User.Nickname,
		ActionUserAvatar:   model.User.Avatar,
		Content:            model.Article.Content,
		ArticleID:          model.ArticleID,
		ArticleTitle:       model.Article.Title,
		CommentID:          model.ID,
	}).Error
	if err != nil {
		logrus.Error(err)
	}
}

// InsertDiggMessage 点赞文章消息
func InsertDiggMessage(model models.ArticleDigg) {
	global.DB.Preload("User").Preload("Article").Take(&model)
	err := global.DB.Create(&models.Message{
		Type:               enum.DiggArticleMessageType,
		RevUserID:          model.Article.UserID,
		ActionUserID:       model.UserID,
		ActionUserNickname: model.User.Nickname,
		ActionUserAvatar:   model.User.Avatar,
		ArticleID:          model.ArticleID,
		ArticleTitle:       model.Article.Title,
	}).Error
	if err != nil {
		logrus.Error(err)
	}
}

// InsertDiggMessage 点赞文章评论消息
func InsertDiggCommentMessage(model models.CommentDigg) {
	global.DB.Preload("Comment.Article").Preload("User").Take(&model)
	err := global.DB.Create(&models.Message{
		Type:               enum.DiggCommentMessageType,
		RevUserID:          model.Comment.UserID,
		ActionUserID:       model.UserID,
		ActionUserNickname: model.User.Nickname,
		ActionUserAvatar:   model.User.Avatar,
		Content:            model.Comment.Content,
		ArticleID:          model.Comment.ArticleID,
		ArticleTitle:       model.Comment.Article.Title,
	}).Error
	if err != nil {
		logrus.Error(err)
	}
}

// InsertCollectArticleMessage 收藏文章消息
func InsertCollectArticleMessage(model models.UserArticleCollect) {
	global.DB.Preload("User").Preload("Article").Take(&model)
	err := global.DB.Create(&models.Message{
		Type:               enum.CollectArticleMessageType,
		RevUserID:          model.Article.UserID,
		ActionUserID:       model.UserID,
		ActionUserNickname: model.User.Nickname,
		ActionUserAvatar:   model.User.Avatar,
		ArticleID:          model.ArticleID,
		ArticleTitle:       model.Article.Title,
	}).Error
	if err != nil {
		logrus.Error(err)
	}
}

// InsertSystemMessage 系统通知消息
func InsertSystemMessage(revUserID uint, title string, content string, linkTitle string, linkHref string) {
	err := global.DB.Create(&models.Message{
		Type:      enum.SystemMessageType,
		RevUserID: revUserID,
		Title:     title,
		Content:   content,
		LinkTitle: linkTitle,
		LinkHref:  linkHref,
	}).Error
	if err != nil {
		logrus.Error(err)
	}
}
