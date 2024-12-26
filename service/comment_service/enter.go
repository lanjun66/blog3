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
