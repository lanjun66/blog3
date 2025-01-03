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

func (ChatApi) UserChatDeleteByUserView(c *gin.Context) {
	cr := middleware.GetBind[models.IDRequest](c)
	var user []models.User
	err := global.DB.Take(&user, cr.ID).Error
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}
	claims := jwts.GetClaims(c)
	// 找和用户之间的消息
	query := global.DB.Where("(send_user_id = ? and rev_user_id = ?) or (send_user_id = ? and rev_user_id = ?)",
		claims.UserID, cr.ID, cr.ID, claims.UserID)

	var chatList []models.Chat
	global.DB.Where(query).Find(&chatList)
	var idList []uint
	for _, model := range chatList {
		idList = append(idList, model.ID)
	}
	// 判断之前代码是不是已经删除
	chatMap := common.ScanMapV2(models.UserChatAction{}, common.ScanOptions{
		Where: global.DB.Where("user_id = ? and chat_id in ?", claims.UserID, idList),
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
