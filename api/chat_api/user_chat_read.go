// api/chat_api/user_chat_read.go
package chat_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/ctype/chat_msg"
	"server/models/enum/chat_msg_type"
	"server/utils/jwts"
)

func (ChatApi) ChatReadView(c *gin.Context) {
	cr := middleware.GetBind[models.IDRequest](c)
	var chat models.Chat
	err := global.DB.Take(&chat, cr.ID).Error
	if err != nil {
		res.FailWithMsg("消息不存在", c)
		return
	}
	item := ChatResponse{
		ChatListResponse: ChatListResponse{
			Chat: models.Chat{
				MsgType: chat_msg_type.MsgReadType,
				Msg: chat_msg.ChatMsg{
					MsgReadMsg: &chat_msg.MsgReadMsg{
						ReadChatID: chat.ID,
					},
				},
			},
		},
	}
	claims := jwts.GetClaims(c)
	var chatAc models.UserChatAction
	err = global.DB.Take(&chatAc, "user_id = ? and chat_id = ?", claims.UserID, cr.ID).Error
	if err != nil {
		global.DB.Create(&models.UserChatAction{
			UserID: claims.UserID,
			ChatID: cr.ID,
			IsRead: true,
		})
		res.SendMsg(OnlineMap, chat.SendUserID, item)
		res.OkWithMsg("消息读取成功", c)
		return
	}
	if chatAc.IsDelete {
		res.FailWithMsg("消息被删除", c)
		return
	}
	res.SendMsg(OnlineMap, chat.SendUserID, item)
	global.DB.Model(&chatAc).Update("is_read", true)
	res.OkWithMsg("消息已读取成功", c)
}
