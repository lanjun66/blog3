package models

type Category struct {
	Models
	Title  string `json:"title"`
	UserID uint   `json:"userID"`
	User   User   `gorm:"foreignKey:UserID" json:"-"` // 用户信息，外键

}
