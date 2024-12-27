// api/comment_api/comment_tree.go
package comment_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/service/comment_service"
)

func (CommentApi) CommentTreeView(c *gin.Context) {
	var cr = middleware.GetBind[models.IDRequest](c)
	var article models.Article
	err := global.DB.Take(&article, "id = ? and status = ? ", cr.ID, enum.ArticlePublished).Error
	if err != nil {
		res.FailWithMsg("文章不存在", c)
		return
	}
	// 查根评论
	var commentList []models.Comment
	global.DB.Find(&commentList, "article_id = ? and parent_id is null ", cr.ID)
	var list = make([]comment_service.CommentResponse, 0)
	for _, comment := range commentList {
		response := comment_service.GetCommentTreeV3(comment.ID)
		list = append(list, *response)
	}
	res.OkWithList(list, len(list), c)
}
