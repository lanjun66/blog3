// models/user_chat_action_model.go
package models

type UserChatAction struct {
	Models
	UserID   uint `json:"userID"`
	ChatID   uint `json:"chatID"`
	IsRead   bool `json:"isRead"`
	IsDelete bool `json:"isDelete"`
}
