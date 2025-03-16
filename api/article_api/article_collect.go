// api/article_api/article_collect.go
package article_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/service/message_service"
	"server/service/redis_service/redis_article"
	"server/utils/jwts"
)

type ArticleCollectRequest struct {
	ArticleID    uint `json:"articleID"`
	CollectionID uint `json:"collectionID"`
}

func (ArticleApi) ArticleCollectView(c *gin.Context) {
	cr := middleware.GetBind[ArticleCollectRequest](c)

	var article models.Article
	err := global.DB.Take(&article, "status = ? and id = ?", enum.ArticlePublished, cr.ArticleID).Error
	if err != nil {
		res.FailWithMsg("文章不存在", c)
		return
	}
	claims := jwts.GetClaims(c)
	var collectModel models.Collect
	if cr.CollectionID == 0 {
		// 是默认收藏夹

		err = global.DB.Take(&collectModel, "user_id = ? and is_default = ?", claims.UserID, 1).Error
		if err != nil {
			//创建一个默认收藏夹
			collectModel.Title = "默认收藏夹"
			collectModel.UserID = claims.UserID
			collectModel.IsDefault = true
			global.DB.Create(&collectModel)
		}
		cr.CollectionID = collectModel.ID
	} else {
		// 判断收藏夹是否存在，并且是否自己创建
		err = global.DB.Take(&collectModel, "user_id = ?", claims.UserID).Error
		if err != nil {
			res.FailWithMsg("收藏夹不存在", c)
			return
		}
	}

	// 判断是否收藏
	var articleCollect models.UserArticleCollect
	err = global.DB.Where(models.UserArticleCollect{
		UserID:    claims.UserID,
		ArticleID: cr.ArticleID,
		CollectID: cr.CollectionID,
	}).Take(&articleCollect).Error
	if err != nil {
		// 收藏
		model := models.UserArticleCollect{
			UserID:    claims.UserID,
			ArticleID: cr.ArticleID,
			CollectID: cr.CollectionID,
		}
		err = global.DB.Create(&model).Error
		if err != nil {
			res.FailWithMsg("收藏失败", c)
			return
		}
		res.OkWithMsg("收藏成功", c)
		// 对收藏夹进行加1
		redis_article.SetCacheCollect(cr.ArticleID, true)
		go message_service.InsertCollectArticleMessage(model)
		global.DB.Model(&collectModel).Update("article_count", gorm.Expr("article_count + 1"))
		return
	}
	// 取消收藏
	err = global.DB.Where(models.UserArticleCollect{
		UserID:    claims.UserID,
		ArticleID: cr.ArticleID,
		CollectID: cr.CollectionID,
	}).Delete(&models.UserArticleCollect{}).Error
	if err != nil {
		res.FailWithMsg("取消收藏失败", c)
		return
	}
	res.OkWithMsg("取消收藏成功", c)
	// 对收藏夹进行减1
	redis_article.SetCacheCollect(cr.ArticleID, false)
	//global.DB.Model(&collectModel).Update("article_count", gorm.Expr("article_count - 1"))
	return
}

func (ArticleApi) ArticleCollectPatchRemoveView(c *gin.Context) {
	var cr = middleware.GetBind[models.RemoveRequest](c)
	claims := jwts.GetClaims(c)
	var userCollectList []models.UserArticleCollect
	global.DB.Find(&userCollectList, "id in ? and user_id = ?", cr.IDList, claims.UserID)
	if len(userCollectList) > 0 {
		global.DB.Delete(&userCollectList)
	}
	msg := fmt.Sprintf("批量移除文章%d条", len(userCollectList))
	res.OkWithMsg(msg, c)
}
