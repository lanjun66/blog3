// api/comment_api/comment_create.go
package comment_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/service/comment_service"
	"server/service/message_service"
	"server/service/redis_service/redis_article"
	"server/service/redis_service/redis_comment"
	"server/utils/jwts"
)

type CommentCreateRequest struct {
	Content   string `json:"content" binding:"required"`
	ArticleID uint   `json:"articleID" binding:"required"`
	ParentID  *uint  `json:"parentID"` // 父评论
}

func (CommentApi) CommentCreateView(c *gin.Context) {
	cr := middleware.GetBind[CommentCreateRequest](c)
	var article models.Article
	err := global.DB.Take(&article, "id = ? and status = ? ", cr.ArticleID, enum.ArticlePublished).Error
	if err != nil {
		res.FailWithMsg("文章不存在", c)
		return
	}
	claims := jwts.GetClaims(c)
	model := models.Comment{
		ArticleID: article.ID,
		Content:   cr.Content,
		ParentID:  cr.ParentID,
		UserID:    claims.UserID,
	}
	// 去找该评论的根评论
	if cr.ParentID != nil {
		// 有父评论
		parentList := comment_service.GetParents(*cr.ParentID)
		// 判断父评论层级是否满足
		if len(parentList)+1 > global.Config.Site.Article.CommentLine {
			res.FailWithMsg("聊的这么火热，可以私信探讨哦~", c)
			return
		}
		if len(parentList) > 0 {
			model.RootParentID = &parentList[len(parentList)-1].ID
			for _, comment := range parentList {
				redis_comment.SetCacheApply(comment.ID, 1)
				// 给父评论发消息
				defer func() {
					go message_service.InsertApplyMessage(model)
				}()
			}
		}
	}
	err = global.DB.Create(&model).Error
	if err != nil {
		res.FailWithMsg("评论发送失败", c)
		return
	}
	go message_service.InsertCommentMessage(model)
	redis_article.SetCacheComment(cr.ArticleID, 1)
	res.OkWithMsg("发布评论成功", c)
}
