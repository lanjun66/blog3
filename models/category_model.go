package models

type Category struct {
	Models
	Title       string    `gorm:"size:32" json:"title"`
	UserID      uint      `json:"userID"`
	User        User      `gorm:"foreignKey:UserID" json:"-"` // 用户信息，外键
	ArticleList []Article `gorm:"foreignkey:CategoryID" json:"-"`
}
