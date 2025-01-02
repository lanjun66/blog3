// api/chat_api/user_chat_delete.go
package chat_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/utils/jwts"
)

func (ChatApi) UserChatDeleteView(c *gin.Context) {
	cr := middleware.GetBind[models.IDRequest](c)
	var chat models.Chat
	err := global.DB.Take(&chat, cr.ID).Error
	if err != nil {
		res.FailWithMsg("消息不存在", c)
		return
	}
	claims := jwts.GetClaims(c)
	// 判断之前代码是不是已经删除
	var chatAc models.UserChatAction
	err = global.DB.Take(&chatAc, "user_id = ? and chat_id = ?", claims.UserID, cr.ID).Error
	if err != nil {
		global.DB.Create(&models.UserChatAction{
			UserID:   claims.UserID,
			ChatID:   cr.ID,
			IsDelete: true,
		})
		res.OkWithMsg("消息删除成功", c)
		return
	}
	if chatAc.IsDelete { // 之前已经删除
		res.FailWithMsg("消息已删除", c)
		return
	}
	global.DB.Model(&chatAc).Update("is_delete", true)
	res.OkWithMsg("消息删除成功", c)
}
