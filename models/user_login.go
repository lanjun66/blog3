// models/user_login.go
package models

type UserLogin struct {
	Models
	UserID uint   `json:"userID"`
	User   User   `gorm:"foreignKey:UserID" json:"-"`
	IP     string `gorm:"size:32" json:"ip"`
	Addr   string `gorm:"size:64" json:"addr"`
	UA     string `gorm:"size:128" json:"ua"`
}
