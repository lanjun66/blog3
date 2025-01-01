// models/chat_model.go
package models

import (
	"server/models/ctype/chat_msg"
	"server/models/enum/chat_msg_type"
)

type Chat struct {
	Models
	SendUserID uint                  `json:"sendUserID"`
	SendUser   User                  `gorm:"foreignerKey:SendUserID" json:"-"`
	RevUserID  uint                  `json:"revUserID"`
	RevUser    User                  `gorm:"foreignerKey:RevUserID" json:"-"`
	MsgType    chat_msg_type.MsgType `json:"msgType"` // 消息类型
	Msg        chat_msg.ChatMsg      `gorm:"type:longtext;serializer:json" json:"msg"`
}
