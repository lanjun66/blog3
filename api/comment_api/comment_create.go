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
		r := comment_service.GetRootComment(*cr.ParentID)
		if r != nil {
			model.RootParentID = &r.ID
		}
	}
	err = global.DB.Create(&model).Error
	if err != nil {
		res.FailWithMsg("评论发送失败", c)
		return
	}
	res.OkWithMsg("发布评论成功", c)
}
