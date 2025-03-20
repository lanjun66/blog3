// service/common_service/enter.go
package comment_service

import (
	"server/global"
	"server/models"
	"server/models/enum/relationship_enum"
	"server/service/redis_service/redis_comment"
	"time"
)

// GetRootComment 获取一个跟评论
func GetRootComment(commentID uint) (model *models.Comment) {
	var comment models.Comment
	err := global.DB.Take(&comment, commentID).Error
	if err != nil {
		return nil
	}
	if comment.ParentID == nil {
		// 无父评论，他就是跟评论
		return &comment
	}
	return GetRootComment(*comment.ParentID)
}

func GetParents(commentID uint) (list []models.Comment) {
	var comment models.Comment
	err := global.DB.Take(&comment, commentID).Error
	if err != nil {
		return
	}
	list = append(list, comment)
	if comment.ParentID != nil {
		// 无父评论，就是根评论
		list = append(list, GetParents(*comment.ParentID)...)
	}
	return
}

// GetCommentTree 获取评论树
func GetCommentTree(model *models.Comment) {
	global.DB.Preload("SubCommentList").Take(model)
	for _, comment := range model.SubCommentList {
		GetCommentTree(comment)
	}
}

// GetCommentTreeV2 获取评论树
func GetCommentTreeV2(id uint) (model *models.Comment) {
	model = &models.Comment{
		Models: models.Models{
			ID: id,
		},
	}
	global.DB.Preload("SubCommentList").Take(model)
	for i := 0; i < len(model.SubCommentList); i++ {
		commentModel := model.SubCommentList[i]
		item := GetCommentTreeV2(commentModel.ID)
		model.SubCommentList[i] = item
	}
	return
}

// GetCommentList评论一维化
func GetCommentList(id uint) (list []models.Comment) {
	model := models.Comment{
		Models: models.Models{ID: id},
	}
	global.DB.Preload("SubCommentList").Take(&model)
	list = append(list, model)
	for _, comment := range model.SubCommentList {
		subList := GetCommentList(comment.ID)
		list = append(list, subList...)
	}
	return
}

type CommentResponse struct {
	ID           uint                           `json:"id"`
	CreatedAt    time.Time                      `json:"createdAt"`
	Content      string                         `json:"content"`
	UserID       uint                           `json:"userID"`
	UserNickname string                         `json:"userNickname"`
	UserAvatar   string                         `json:"userAvatar"`
	ArticleID    uint                           `json:"articleID"`
	ParentID     *uint                          `json:"parentID"`
	DiggCount    int                            `json:"diggCount"`
	ApplyCount   int                            `json:"applyCount"`
	SubComments  []*CommentResponse             `json:"subComments"`
	IsDigg       bool                           `json:"isDigg"`
	Relationship relationship_enum.Relationship `json:"relationship"`
}

func GetCommentTreeV3(id uint, userRelationshipMap map[uint]relationship_enum.Relationship, userDiggMap map[uint]bool) (res *CommentResponse) {
	return getCommentTreeV3(id, 1, userRelationshipMap, userDiggMap)
}
func getCommentTreeV3(id uint, line int, userRelationshipMap map[uint]relationship_enum.Relationship, userDiggMap map[uint]bool) (res *CommentResponse) {
	model := &models.Comment{
		Models: models.Models{ID: id},
	}
	global.DB.Preload("User").Preload("SubCommentList").Take(model)
	res = &CommentResponse{
		ID:           model.ID,
		CreatedAt:    model.CreatedAt,
		Content:      model.Content,
		UserID:       model.UserID,
		UserNickname: model.User.Nickname,
		UserAvatar:   model.User.Avatar,
		ArticleID:    model.ArticleID,
		ParentID:     model.ParentID,
		DiggCount:    model.DiggCount + redis_comment.GetCacheDigg(model.ID),
		ApplyCount:   redis_comment.GetCacheApply(model.ID),
		SubComments:  make([]*CommentResponse, 0),
		IsDigg:       userDiggMap[model.ID],
		Relationship: userRelationshipMap[model.UserID],
	}
	if line >= global.Config.Site.Article.CommentLine {
		return
	}
	for _, commentModel := range model.SubCommentList {
		res.SubComments = append(res.SubComments, getCommentTreeV3(commentModel.ID, line+1, userRelationshipMap, userDiggMap))
	}
	return
}
