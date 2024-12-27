// api/comment_api/comment_digg.go
package comment_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/service/redis_service/redis_comment"
	"server/utils/jwts"
)

func (CommentApi) CommentDiggView(c *gin.Context) {
	cr := middleware.GetBind[models.IDRequest](c)

	var comment models.Comment
	err := global.DB.Take(&comment, cr.ID).Error
	if err != nil {
		res.FailWithMsg("评论不存在", c)
		return
	}
	claims := jwts.GetClaims(c)
	// 查一下之前有没有过
	var userDiggComment models.CommentDigg
	err = global.DB.Model(models.CommentDigg{}).Take(&userDiggComment, "user_id = ? and comment_id = ?", claims.UserID, comment.ID).Error
	if err != nil {
		// 点赞
		err = global.DB.Create(&models.CommentDigg{
			UserID:    claims.UserID,
			CommentID: cr.ID,
		}).Error
		if err != nil {
			res.FailWithMsg("点赞失败", c)
			return
		}
		redis_comment.SetCacheDigg(cr.ID, 1)
		res.OkWithMsg("点赞成功", c)
		return
	}

	global.DB.Model(models.CommentDigg{}).Delete("user_id = ? and comment_id = ?", claims.UserID, comment.ID)
	res.OkWithMsg("取消点赞成功", c)
	redis_comment.SetCacheDigg(cr.ID, -1)
	return
}
