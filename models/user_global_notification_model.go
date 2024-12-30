// models/user_global_notification_model.go
package models

type UserGlobalNotification struct {
	Models
	NotificationID uint `json:"notificationID"`
	UserID         uint `json:"userID"`
	IsRead         bool `json:"isRead"`
	IsDelete       bool `json:"isDelete"`
}
