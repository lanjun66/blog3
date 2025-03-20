// api/comment_api/comment_tree.go
package comment_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/models/enum/relationship_enum"
	"server/service/comment_service"
	"server/service/focus_service"
	"server/utils"
	"server/utils/jwts"
)

func (CommentApi) CommentTreeView(c *gin.Context) {
	var cr = middleware.GetBind[models.IDRequest](c)
	var article models.Article
	err := global.DB.Take(&article, "id = ? and status = ? ", cr.ID, enum.ArticlePublished).Error
	if err != nil {
		res.FailWithMsg("文章不存在", c)
		return
	}
	var userRelationshipMap = map[uint]relationship_enum.Relationship{}
	var userDiggCommentMap = map[uint]bool{}
	claims, err := jwts.ParseTokenByGin(c)
	if err == nil && claims != nil {
		// 登录
		var commentList []models.Comment // 文章id列表

		global.DB.Find(&commentList, "article_id = ? ", cr.ID)
		if len(commentList) > 0 {
			// 查我点赞的评论id列表
			var commentIDList []uint
			var userIDList []uint
			for _, model := range commentList {
				commentIDList = append(commentIDList, model.ID)
				userIDList = append(userIDList, model.UserID)
			}
			userIDList = utils.Unique(userIDList) //对用户Id去重
			userRelationshipMap = focus_service.CalUserPatchRelationShip(claims.UserID, userIDList)
			var commentDiggList []models.CommentDigg
			global.DB.Debug().Find(&commentDiggList, "user_id = ? and comment_id in ? ", claims.UserID, commentIDList)
			for _, model := range commentDiggList {
				userDiggCommentMap[model.CommentID] = true
			}
		}
	}
	// 查根评论
	var commentList []models.Comment
	global.DB.Order("created_at desc").Find(&commentList, "article_id = ? and parent_id is null ", cr.ID)
	var list = make([]comment_service.CommentResponse, 0)
	for _, comment := range commentList {
		response := comment_service.GetCommentTreeV3(comment.ID, userRelationshipMap, userDiggCommentMap)
		list = append(list, *response)
	}
	res.OkWithList(list, len(list), c)
}
