// service/common_service/enter.go
package comment_service

import (
	"server/global"
	"server/models"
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
