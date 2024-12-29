// service/message_service/enter.go
package message_service

import (
	"github.com/sirupsen/logrus"
	"server/global"
	"server/models"
	"server/models/enum"
)

func InsertCommentMessage(model models.Comment) {
	global.DB.Preload("User").Preload("Article").Take(&model)
	err := global.DB.Create(&models.Message{
		Type:               enum.CommentMessageType,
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
