// api/site_msg_api/site_msg_remove.go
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

type SiteMsgRemoveRequest struct {
	ID uint `json:"id"`
	T  int8 `json:"t"` // 一键已读的类型
}

func (SiteMsgApi) SiteMsgRemoveView(c *gin.Context) {
	cr := middleware.GetBind[SiteMsgRemoveRequest](c)
	claims := jwts.GetClaims(c)

	if cr.ID != 0 {
		// 找这个消息是不是当前用户
		var msg models.Message
		err := global.DB.Take(&msg, "id = ? and rev_user_id = ?", cr.ID, claims.UserID).Error
		if err != nil {
			res.FailWithMsg("消息不存在", c)
			return
		}
		global.DB.Delete(&msg)
		res.OkWithMsg("消息删除成功", c)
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
	global.DB.Find(&msgList, "rev_user_id = ? and type in ?", claims.UserID, typeList)

	if len(msgList) > 0 {
		global.DB.Delete(&msgList)
	}
	msg := fmt.Sprintf("批量删除%d条消息成功", len(msgList))
	res.OkWithMsg(msg, c)
}
