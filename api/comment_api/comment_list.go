// api/comment_api/comment_list.go
package comment_api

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
	"server/service/redis_service/redis_comment"
	"server/utils/jwts"
	"time"
)

type CommentListRequest struct {
	common.PageInfo
	ArticleID uint `form:"ArticleID"`
	UserID    uint `form:"UserID"`
	Type      uint `form:"type" binding:"required,oneof=1 2 3"` // 1. 查看我发文章的评论 2. 查我发布的评论 3. 管理员看所有的评论
}
type CommentListResponse struct {
	ID           uint                           `json:"id"`
	CreatedAt    time.Time                      `json:"createdAt"`
	Content      string                         `json:"content"`
	UserID       uint                           `json:"userID"`
	UserNickname string                         `json:"userNickname"`
	UserAvatar   string                         `json:"userAvatar"`
	ArticleID    uint                           `json:"articleID"`
	ArticleTitle string                         `json:"articleTitle"`
	ArticleCover string                         `json:"articleCover"`
	DiggCount    int                            `json:"diggCount"`
	Relationship relationship_enum.Relationship `json:"relationship,omitempty"`
	IsMe         bool                           `json:"isMe"`
}

func (CommentApi) CommentListView(c *gin.Context) {
	cr := middleware.GetBind[CommentListRequest](c)
	query := global.DB.Where("")
	claims := jwts.GetClaims(c)
	switch cr.Type {
	case 1: // 查看我发文章的评论
		// 查我发了哪些文章
		var articleIDList []uint
		global.DB.Model(models.Article{}).
			Where("user_id = ? and status = ?", claims.UserID, enum.ArticlePublished).
			Select("id").Scan(&articleIDList)
		query.Where("article_id in ?", articleIDList)
		cr.UserID = 0
	case 2: // 查我发布的评论
		cr.UserID = claims.UserID
	}
	_list, count, _ := common.ListQuery(models.Comment{
		ArticleID: cr.ArticleID,
		UserID:    cr.UserID,
	}, common.Options{
		PageInfo: cr.PageInfo,
		Likes:    []string{"content"},
		Preloads: []string{"User", "Article"},
		Where:    query,
	})
	var RelationMap = map[uint]relationship_enum.Relationship{}
	if cr.Type == 1 {
		var userIDList []uint
		for _, model := range _list {
			userIDList = append(userIDList, model.UserID)
		}
		RelationMap = focus_service.CalUserPatchRelationShip(claims.UserID, userIDList)
	}
	var list = make([]CommentListResponse, 0)
	for _, model := range _list {
		list = append(list, CommentListResponse{
			ID:           model.ID,
			CreatedAt:    model.CreatedAt,
			Content:      model.Content,
			UserID:       model.UserID,
			UserNickname: model.User.Nickname,
			UserAvatar:   model.User.Avatar,
			ArticleID:    model.ArticleID,
			ArticleTitle: model.Article.Title,
			ArticleCover: model.Article.Cover,
			DiggCount:    model.DiggCount + redis_comment.GetCacheDigg(model.ID),
			Relationship: RelationMap[model.UserID],
			IsMe:         model.UserID == claims.UserID,
		})
	}
	res.OkWithList(list, count, c)
}
