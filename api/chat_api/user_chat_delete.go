// api/chat_api/user_chat_delete.go
package chat_api

import (
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/utils/jwts"
)

func (ChatApi) UserChatDeleteView(c *gin.Context) {
	cr := middleware.GetBind[models.RemoveRequest](c)
	var chatList []models.Chat
	global.DB.Find(&chatList, "id in ?", cr.IDList)

	claims := jwts.GetClaims(c)
	// 判断之前代码是不是已经删除
	chatMap := common.ScanMapV2(models.UserChatAction{}, common.ScanOptions{
		Where: global.DB.Where("user_id = ? and chat_id in ?", claims.UserID, cr.IDList),
		Key:   "ChatID",
	})
	var addChatAc []models.UserChatAction
	var updateChatAcIDList []uint
	for _, model := range chatList {
		// 判断消息是不是删过
		chat, ok := chatMap[model.ID]
		if !ok {
			addChatAc = append(addChatAc, models.UserChatAction{
				UserID:   claims.UserID,
				ChatID:   model.ID,
				IsDelete: true,
			})
			continue
		}
		if chat.IsDelete {
			continue
		}
		updateChatAcIDList = append(updateChatAcIDList, chat.ID)
	}
	if len(addChatAc) > 0 {
		err := global.DB.Create(&addChatAc).Error
		if err != nil {
			res.FailWithMsg("删除消息失败", c)
			return
		}
	}

	if len(updateChatAcIDList) > 0 {
		global.DB.Model(&models.UserChatAction{}).Where("id in ?", updateChatAcIDList).Update("is_delete", true)
	}

	res.OkWithMsg("消息删除成功", c)
}
