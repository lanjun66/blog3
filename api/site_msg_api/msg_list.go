// api/site_msg_api/msg_list.go
package site_msg_api

import (
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/models/enum/relationship_enum"
	"server/service/focus_service"
	"server/utils/jwts"
)

type SiteMsgListRequest struct {
	common.PageInfo
	T int8 `form:"t" binding:"required,oneof= 1 2 3"` // 1.评论和回复 2. 赞和收藏 3. 系统
}

type SiteMsgListResponse struct {
	models.Message
	Relationship relationship_enum.Relationship `json:"relationship"`
}

func (SiteMsgApi) SiteMsgListView(c *gin.Context) {
	cr := middleware.GetBind[SiteMsgListRequest](c)
	claims := jwts.GetClaims(c)
	var typeList []enum.MessageType
	switch cr.T {
	case 1:
		typeList = append(typeList, enum.CommentMessageType, enum.ApplyMessageType)
	case 2:
		typeList = append(typeList, enum.DiggCommentMessageType, enum.DiggArticleMessageType, enum.CollectArticleMessageType)
	case 3:
		typeList = append(typeList, enum.SystemMessageType)
	}
	_list, count, _ := common.ListQuery(models.Message{
		RevUserID: claims.UserID,
	}, common.Options{
		PageInfo: cr.PageInfo,
		Where:    global.DB.Where("type in ? ", typeList),
	})

	var userIDList []uint
	for _, model := range _list {
		if model.ActionUserID != 0 {
			userIDList = append(userIDList, model.ActionUserID)
		}
	}
	var m = map[uint]relationship_enum.Relationship{}
	if len(userIDList) > 0 {
		m = focus_service.CalUserPatchRelationShip(claims.UserID, userIDList)
	}
	var list = make([]SiteMsgListResponse, 0)
	for _, model := range _list {
		list = append(list, SiteMsgListResponse{
			Message:      model,
			Relationship: m[model.ActionUserID],
		})
	}
	res.OkWithList(list, count, c)
}
