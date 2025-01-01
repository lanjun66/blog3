// api/chat_api/enter.go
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

type ChatApi struct{}

type ChatListRequest struct {
	common.PageInfo
	UserID uint `form:"userID" binding:"required"`
}

type ChatListResponse struct {
	models.Chat
	SendUserNickname string `json:"sendUserNickname"`
	SendUserAvatar   string `json:"sendUserAvatar"`
	RevUserNickname  string `json:"revUserNickname"`
	RevUserAvatar    string `json:"revUserAvatar"`
	IsMe             bool   `json:"isMe"` // 是我发的
}

func (ChatApi) ChatListView(c *gin.Context) {
	cr := middleware.GetBind[ChatListRequest](c)
	claims := jwts.GetClaims(c)
	query := global.DB.Where("(send_user_id = ? and rev_user_id = ?) or (send_user_id = ? and rev_user_id = ?)",
		cr.UserID, claims.UserID, claims.UserID, cr.UserID)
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
		}
		if model.SendUserID == claims.UserID {
			item.IsMe = true
		}
		list = append(list, item)
	}
	res.OkWithList(list, count, c)
}
