// models/user_article_watch_history.go
package models

type UserArticleWatchHistory struct {
	Models
	UserID    uint    `json:"userID"`
	User      User    `gorm:"foreignKey:UserID" json:"-"`
	ArticleID uint    `json:"articleID"`
	Article   Article `gorm:"foreignKey:ArticleID" json:"-"`
}
