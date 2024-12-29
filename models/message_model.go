// models/message_model.go
package models

import "server/models/enum"

type Message struct {
	Models
	Type               enum.MessageType `json:"type"`
	RevUserID          uint             `json:"revUserID"` // 接收人的ID
	ActionUserID       uint             `json:"actionUserID"`
	ActionUserNickname string           `json:"actionUserNickname"`
	ActionUserAvatar   string           `json:"actionUserAvatar"`
	Title              string           `json:"title"`
	Content            string           `json:"content"`
	ArticleID          uint             `json:"articleID"`
	ArticleTitle       string           `json:"articleTitle"`
	CommentID          uint             `json:"commentID"`
	LinkTitle          string           `json:"linkTitle"`
	LinkHref           string           `json:"linkHref"`
	IsRead             bool             `json:"isRead"`
}

type UserMessageConf struct {
	UserID               uint `gorm:"primaryKey;unique" json:"userID"`
	User                 User `gorm:"foreignKey:UserID" json:"-"`
	PublicCommentMessage bool `json:"publicCommentMessage"` // 开启回复和评论
	PublicDiggMessage    bool `json:"publicDiggMessage"`    // 开启点赞和收藏
	PublicPrivateChat    bool `json:"publicPrivateChat"`    // 开启私聊
}
