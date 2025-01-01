// api/chat_api/enter.go
package chat_api

import (
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/utils/jwts"
)

type ChatApi struct{}

type ChatListRequest struct {
	common.PageInfo
	SendUserID uint `form:"sendUserID"`
	RevUserID  uint `form:"revUserID" binding:"required"`
	Type       int8 `form:"type" binding:"required,oneof=1 2"`
}

type ChatListResponse struct {
	models.Chat
	SendUserNickname string `json:"sendUserNickname"`
	SendUserAvatar   string `json:"sendUserAvatar"`
	RevUserNickname  string `json:"revUserNickname"`
	RevUserAvatar    string `json:"revUserAvatar"`
	IsMe             bool   `json:"isMe"`   // 是我发的
	IsRead           bool   `json:"isRead"` //消息是否已读
}

func (ChatApi) ChatListView(c *gin.Context) {
	cr := middleware.GetBind[ChatListRequest](c)
	claims := jwts.GetClaims(c)
	var deleteIDList []uint
	var userChatActionList []models.UserChatAction
	var chatReadMap = map[uint]bool{}
	global.DB.Find(&userChatActionList, "user_id = ? and (is_delete = ? or is_delete is null)", cr.RevUserID, false)
	for _, model := range userChatActionList {
		chatReadMap[model.ChatID] = true
	}
	switch cr.Type {
	case 1: // 前台用户调
		cr.SendUserID = claims.UserID
		// 找我删除的消息
		global.DB.Model(models.UserChatAction{}).
			Where("user_id = ? and is_delete = ?", claims.UserID, true).
			Select("chat_id").Scan(&deleteIDList)
	case 2:
		if claims.Role != enum.AdminRole {
			res.FailWithMsg("权限错误", c)
			return
		}
		if cr.SendUserID == 0 {
			res.FailWithMsg("SendUserID必填", c)
			return
		}
	}
	query := global.DB.Where("(send_user_id = ? and rev_user_id = ?) or (send_user_id = ? and rev_user_id = ?)",
		cr.SendUserID, cr.RevUserID, cr.RevUserID, cr.SendUserID)
	if len(deleteIDList) > 0 {
		query.Where("id not in ?", deleteIDList)
	}
	cr.Order = "created_at desc"
	_list, count, _ := common.ListQuery(models.Chat{}, common.Options{
		PageInfo: cr.PageInfo,
		Preloads: []string{"SendUser", "RevUser"},
		Where:    query,
	})
	var list = make([]ChatListResponse, 0)
	for _, model := range _list {
		item := ChatListResponse{
			Chat:             model,
			SendUserNickname: model.SendUser.Nickname,
			SendUserAvatar:   model.SendUser.Avatar,
			RevUserNickname:  model.RevUser.Nickname,
			RevUserAvatar:    model.RevUser.Avatar,
			IsRead:           chatReadMap[model.ID],
		}
		if model.SendUserID == claims.UserID {
			item.IsMe = true
		}
		list = append(list, item)
	}
	res.OkWithList(list, count, c)
}
