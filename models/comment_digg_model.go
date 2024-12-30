// models/mappings/comment_digg_model.go
package models

import "time"

type CommentDigg struct {
	Models
	UserID    uint      `gorm:"uniqueIndex:idx_name" json:"userID"`
	User      User      `gorm:"foreignKey:UserID" json:"-"` // 用户信息，外键
	CommentID uint      `gorm:"uniqueIndex:idx_name" json:"commentID"`
	Comment   Comment   `gorm:"foreignKey:CommentID" json:"-"` // 文章信息，外键
	CreatedAt time.Time `json:"createdAt" `                    // 点赞的时间
}
