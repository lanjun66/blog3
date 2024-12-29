// api/comment_api/comment_remove.go
package comment_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/service/comment_service"
	"server/service/message_service"
	"server/service/redis_service/redis_comment"
	"server/utils/jwts"
)

func (CommentApi) CommentRemoveApi(c *gin.Context) {
	var cr = middleware.GetBind[models.IDRequest](c)
	claims := jwts.GetClaims(c)
	var model models.Comment
	err := global.DB.Preload("Article").Take(&model, cr.ID).Error
	if err != nil {
		res.FailWithMsg("评论不存在", c)
		return
	}
	if claims.Role != enum.AdminRole {
		// 普通用户只能删自己发的评论，或者自己发的文章的评论
		if !(model.UserID == claims.UserID || model.Article.UserID == claims.UserID) {
			res.FailWithMsg("权限错误", c)
			return
		}
	}
	go message_service.InsertSystemMessage(model.UserID, "管理员删除了你的评论", fmt.Sprintf("%s 内容不符合社区规范", model.Content), "", "")
	// 找子评论，找所有评论数的父评论
	subList := comment_service.GetCommentList(model.ID)
	if model.ParentID != nil {
		// 有父评论
		parentList := comment_service.GetParents(*model.ParentID)
		for _, sub := range parentList {
			redis_comment.SetCacheApply(sub.ID, -len(subList))
		}
	}
	global.DB.Delete(&subList)
	msg := fmt.Sprintf("删除成功，共删除 %d条", len(subList))
	res.OkWithMsg(msg, c)
	return
}
