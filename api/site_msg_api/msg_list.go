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
	"server/utils/jwts"
)

type SiteMsgListRequest struct {
	common.PageInfo
	T int8 `form:"t" binding:"required,oneof= 1 2 3"` // 1.评论和回复 2. 赞和收藏 3. 系统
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
	list, count, _ := common.ListQuery(models.Message{
		RevUserID: claims.UserID,
	}, common.Options{
		PageInfo: cr.PageInfo,
		Where:    global.DB.Where("type in ? ", typeList),
	})
	res.OkWithList(list, count, c)
}
