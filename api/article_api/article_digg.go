// api/article_api/article_digg.go
package article_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/service/message_service"
	"server/service/redis_service/redis_article"
	"server/utils/jwts"
)

func (ArticleApi) ArticleDigView(c *gin.Context) {
	cr := middleware.GetBind[models.IDRequest](c)

	var article models.Article
	err := global.DB.Take(&article, "status = ? and id = ?", enum.ArticlePublished, cr.ID).Error
	if err != nil {
		res.FailWithMsg("文章不存在", c)
		return
	}
	claims := jwts.GetClaims(c)
	// 查一下之前有没有过
	var userDiggArticle models.ArticleDigg
	err = global.DB.Model(models.ArticleDigg{}).Take(&userDiggArticle, "user_id = ? and article_id = ?", claims.UserID, article.ID).Error
	if err != nil {
		// 点赞
		model := models.ArticleDigg{
			UserID:    claims.UserID,
			ArticleID: cr.ID,
		}
		err = global.DB.Create(&model).Error
		if err != nil {
			res.FailWithMsg("点赞失败", c)
			return
		}
		redis_article.SetCacheDigg(cr.ID, true)
		// 给文章拥有者发消息
		go message_service.InsertDiggMessage(model)
		res.OkWithMsg("点赞成功", c)
		return
	}

	global.DB.Model(models.ArticleDigg{}).Delete("user_id = ? and article_id = ?", claims.UserID, article.ID)
	res.OkWithMsg("取消点赞成功", c)
	redis_article.SetCacheDigg(cr.ID, false)
	return
}
