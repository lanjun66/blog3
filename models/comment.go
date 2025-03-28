// models/comment.go
package models

type Comment struct {
	Models
	Content        string     `gorm:"size:256" json:"content"`
	UserID         uint       `gorm:"index" json:"userID"`
	User           User       `gorm:"foreignKey:UserID" json:"-"`
	ArticleID      uint       `gorm:"index" json:"articleID"`
	Article        Article    `gorm:"foreignKey:ArticleID" json:"-"`
	ParentID       *uint      `json:"parentID"` // 父评论
	ParentModel    *Comment   `gorm:"foreignKey:ParentID" json:"-"`
	SubCommentList []*Comment `gorm:"foreignKey:ParentID" json:"-"` //子评论列表
	RootParentID   *uint      `json:"rootParentID"`                 // 根评论
	DiggCount      int        `json:"diggCount"`                    // 评论点赞数
	ApplyCount     int        `json:"applyCount"`                   //评论回复数
}
