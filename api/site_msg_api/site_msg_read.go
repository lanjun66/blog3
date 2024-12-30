// api/site_msg_api/site_msg_read.go
package site_msg_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/utils/jwts"
)

type SiteMsgReadRequest struct {
	ID uint `json:"id"`
	T  int8 `json:"t"` // 一键已读的类型
}

func (SiteMsgApi) SiteMsgReadView(c *gin.Context) {
	cr := middleware.GetBind[SiteMsgReadRequest](c)
	claims := jwts.GetClaims(c)

	if cr.ID != 0 {
		// 找这个消息是不是当前用户
		var msg models.Message
		err := global.DB.Take(&msg, "id = ? and rev_user_id = ?", cr.ID, claims.UserID).Error
		if err != nil {
			res.FailWithMsg("消息不存在", c)
			return
		}

		if msg.IsRead {
			res.FailWithMsg("消息已读取", c)
			return
		}
		global.DB.Model(&msg).Update("is_read", true)
		res.OkWithMsg("消息读取成功", c)
		return
	}
	var typeList []enum.MessageType
	switch cr.T {
	case 1:
		typeList = append(typeList, enum.CommentMessageType, enum.ApplyMessageType)
	case 2:
		typeList = append(typeList, enum.DiggCommentMessageType, enum.DiggArticleMessageType, enum.CollectArticleMessageType)
	case 3:
		typeList = append(typeList, enum.SystemMessageType)
	}
	var msgList []models.Message
	global.DB.Debug().Find(&msgList, "rev_user_id = ? and type in ? and is_read = ?", claims.UserID, typeList, false)

	if len(msgList) > 0 {
		global.DB.Model(&msgList).Update("is_read", true)
	}
	msg := fmt.Sprintf("批量读取%d条消息成功", len(msgList))
	res.OkWithMsg(msg, c)
}
