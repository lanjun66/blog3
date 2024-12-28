// models/collect.go
package models

import (
	"gorm.io/gorm"
	"server/service/redis_service/redis_article"
)

// Collect 收藏夹
type Collect struct {
	Models
	Title       string               `gorm:"size:32" json:"title"`
	Abstract    string               `gorm:"size:256" json:"abstract"`
	Cover       string               `gorm:"size:256" json:"cover"`
	ArticleList []UserArticleCollect `gorm:"foreignKey:CollectID" json:"-"`
	UserID      uint                 `gorm:"not null" json:"userID"` // 用户ID
	IsDefault   bool                 `json:"isDefault"`              // 是否默认收藏夹
	User        User                 `gorm:"foreignKey:UserID" json:"-"`
}

// 文章收藏表
type UserArticleCollect struct {
	Models
	UserID    uint    `gorm:"uniqueIndex:idx_name" json:"userID"`
	User      User    `gorm:"foreignKey:UserID" json:"-"`
	ArticleID uint    `gorm:"uniqueIndex:idx_name" json:"articleID"`
	Article   Article `gorm:"foreignKey:ArticleID" json:"-"`
	CollectID uint    `gorm:"uniqueIndex:idx_name" json:"collectID"` // 收藏夹id
	Collect   Collect `gorm:"foreignKey:CollectID" json:"-"`         // 属于哪一个收藏夹
}

func (u *UserArticleCollect) BeforeDelete(db *gorm.DB) (err error) {
	redis_article.SetCacheCollect(u.ArticleID, false)
	return
}
