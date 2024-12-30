// models/user_focus_model.go
package models

type UserFocus struct {
	Models
	UserID      uint `json:"userID"`
	User        User `gorm:"foreignKey:UserID" json:"-"`
	FocusUserID uint `json:"focusUserID"` // 关注的用户
	FocusUser   User `gorm:"foreignKey:FocusUserID" json:"-"`
}
