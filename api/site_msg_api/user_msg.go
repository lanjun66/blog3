// api/site_msg_api/user_msg.go
package site_msg_api

import (
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/models"
	"server/models/enum"
	"server/utils/jwts"
)

type UserMsgResponse struct {
	CommentMsgCount int `json:"commentMsgCount"`
	DiggMsgCount    int `json:"diggMsgCount"`
	PrivateMsgCount int `json:"privateMsgCount"`
	SystemMsgCount  int `json:"systemMsgCount"`
}

func (SiteMsgApi) UserMsgView(c *gin.Context) {
	claims := jwts.GetClaims(c)
	var msgList []models.Message
	global.DB.Find(&msgList, "rev_user_id = ? and is_read = ?", claims.UserID, false)

	var data UserMsgResponse
	for _, model := range msgList {
		switch model.Type {
		case enum.CommentMessageType, enum.ApplyMessageType:
			data.CommentMsgCount++
		case enum.DiggArticleMessageType, enum.DiggCommentMessageType, enum.CollectArticleMessageType:
			data.DiggMsgCount++
		case enum.SystemMessageType:
			data.SystemMsgCount++
		}
	}
	//算未读私信总数
	var chatList []models.Chat
	global.DB.Find(&chatList, "rev_user_id = ?", claims.UserID)
	var chatIDList []uint
	for _, chat := range chatList {
		chatIDList = append(chatIDList, chat.ID)
	}
	chatAcMap := common.ScanMapV2(models.UserChatAction{}, common.ScanOptions{
		Where: global.DB.Where("chat_id in ?", chatIDList),
	})

	for _, model := range chatList {
		_, ok := chatAcMap[model.ID]
		if !ok {
			data.PrivateMsgCount++
			continue
		}
	}
	// 过滤删除的信息，取未读信息
	var userReadMsgIDList []uint
	global.DB.Model(models.UserGlobalNotification{}).
		Where("user_id = ? and (is_read = ? or is_delete = ?)", claims.UserID, true, true).
		Select("id").Scan(&userReadMsgIDList)

	// 算未读的全局消息
	var systemMsg []models.GlobalNotification
	query := global.DB.Where("")
	if len(userReadMsgIDList) > 0 {
		query.Where("id not in ?", userReadMsgIDList)
	}
	global.DB.Where(query).Find(&systemMsg)
	data.SystemMsgCount += len(systemMsg)
	res.OkWithData(data, c)
}
