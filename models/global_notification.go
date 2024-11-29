// models/global_notification.go
package models

// GlobalNotification 全局通知表
type GlobalNotification struct {
	Models
	Title   string `gorm:"size:32" json:"title"`
	Icon    string `gorm:"size:256" json:"icon"`
	Content string `gorm:"size:64" json:"content"`
	Href    string `gorm:"size:256" json:"href"` // 用户点击链接跳转消息
}
