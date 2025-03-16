// api/article_api/article_detail.go
package article_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/service/redis_service/redis_article"
	"server/utils/jwts"
)

type ArticleDetailResponse struct {
	models.Article
	Username      string  `json:"username"`
	Nickname      string  `json:"nickname"`
	UserAvatar    string  `json:"userAvatar"`
	CategoryTitle *string `json:"categoryTitle"`
	IsDigg        bool    `json:"isDigg"`
	IsCollect     bool    `json:"isCollect"`
}

func (ArticleApi) ArticleDetailView(c *gin.Context) {
	cr := middleware.GetBind[models.IDRequest](c)
	// 未登录用户，只能看到发布成功文章
	// 登录用户，只能看到自己所有的文章
	// 管理员，能看到全部的文章
	var article models.Article
	err := global.DB.Preload("User").Preload("Category").Take(&article, cr.ID).Error
	if err != nil {
		res.FailWithMsg("文章不存在", c)
		return
	}

	claims, err := jwts.ParseTokenByGin(c)
	if err != nil {
		// 未登录
		if article.Status != enum.ArticlePublished {
			res.FailWithMsg("文章不存在", c)
			return
		}
	}
	data := ArticleDetailResponse{
		Article:    article,
		Username:   article.User.Username,
		Nickname:   article.User.Nickname,
		UserAvatar: article.User.Avatar,
	}
	if err == nil && claims != nil {
		switch claims.Role {
		case enum.UserRole:
			if claims.UserID != article.UserID {
				if article.Status != enum.ArticlePublished {
					res.FailWithMsg("文章不存在", c)
					return
				}
			}
		}
		// 用户收藏文章，点赞文章
		var userDiggModel models.ArticleDigg
		err = global.DB.Take(&userDiggModel, "user_id = ? and article_id = ?", claims.UserID, article.ID).Error
		if err == nil {
			data.IsDigg = true
		}
		var userCollectModel models.UserArticleCollect
		err = global.DB.Take(&userCollectModel, "user_id = ? and article_id = ?", claims.UserID, article.ID).Error
		if err == nil {
			data.IsCollect = true
		}
	}
	lookCount := redis_article.GetCacheLook(article.ID)
	diggCount := redis_article.GetCacheDigg(article.ID)
	CollectCount := redis_article.GetCacheCollect(article.ID)
	CommentCount := redis_article.GetCacheComment(article.ID)
	article.DiggCount = article.DiggCount + diggCount
	article.LookCount = article.LookCount + lookCount
	article.CollectCount = article.CollectCount + CollectCount
	article.CommentCount = article.CommentCount + CommentCount

	if article.Category != nil {
		data.CategoryTitle = &article.Category.Title
	}
	res.OkWithData(data, c)
}
