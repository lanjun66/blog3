// api/site_msg_api/user_site_message_conf.go
package site_msg_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/utils/jwts"
	"server/utils/mps"
)

func (SiteMsgApi) UserSiteMessageConfView(c *gin.Context) {
	claims := jwts.GetClaims(c)

	var userMsgConf models.UserMessageConf
	err := global.DB.Take(&userMsgConf, "user_id = ?", claims.UserID).Error
	if err != nil {
		res.FailWithMsg("用户消息配置不存在", c)
		return
	}
	res.OkWithData(userMsgConf, c)
}

type UserMessageUpdateRequest struct {
	PublicCommentMessage *bool `json:"publicCommentMessage" u:"public_comment_message"` // 开启回复和评论
	PublicDiggMessage    *bool `json:"publicDiggMessage" u:"public_digg_message"`       // 开启点赞和收藏
	PublicPrivateChat    *bool `json:"publicPrivateChat" u:"public_private_chat"`       // 开启私聊
}

func (SiteMsgApi) UserSiteMessageConfUpdateView(c *gin.Context) {
	var cr = middleware.GetBind[UserMessageUpdateRequest](c)
	claims := jwts.GetClaims(c)

	var userMsgConf models.UserMessageConf
	err := global.DB.Take(&userMsgConf, "user_id = ?", claims.UserID).Error
	if err != nil {
		res.FailWithMsg("用户消息配置不存在", c)
		return
	}
	mp := mps.StructToMap(cr, "u")
	global.DB.Model(&userMsgConf).Updates(mp)
	res.OkWithData(userMsgConf, c)
}
