// api/user_api/user_article_top.go
package user_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/utils/jwts"
)

type UserArticleTopRequest struct {
	ArticleID uint `json:"articleID" binding:"required"`        //文章id
	Type      int8 `json:"type" binding:"required,oneof=0 1 2"` // 1 2
}

func (UserApi) UserArticleTopView(c *gin.Context) {
	cr := middleware.GetBind[UserArticleTopRequest](c)
	var model models.Article
	err := global.DB.Take(&model, cr.ArticleID).Error
	if err != nil {
		res.FailWithMsg("文章不存在", c)
		return
	}
	claims := jwts.GetClaims(c)
	switch cr.Type {
	case 1:
		// 用户置顶文章
		// 验证文章是不是自己的
		if model.UserID != claims.UserID {
			res.FailWithMsg("用户只能置顶自己的文章", c)
			return
		}

		if model.Status != enum.ArticlePublished {
			res.FailWithMsg("用户只能置顶已发布的文章", c)
			return
		}
		// 判断之前有没有置顶过
		var userTopArticleList []models.UserTopArticle
		global.DB.Find(&userTopArticleList, "user_id = ?", claims.UserID)

		if len(userTopArticleList) == 1 {
			uta := userTopArticleList[0]
			if uta.ArticleID != cr.ArticleID {
				res.FailWithMsg("普通用户只能置顶一篇文章", c)
				return
			}
		}

		if len(userTopArticleList) == 0 {
			//置顶
			global.DB.Create(&models.UserTopArticle{
				UserID:    claims.UserID,
				ArticleID: cr.ArticleID,
			})
			res.OkWithMsg("置顶文章成功", c)
			return
		}
		uta := userTopArticleList[0]
		global.DB.Delete(&uta)
		res.OkWithMsg("取消置顶成功", c)
		return
	case 2:
		// 管理员置顶文章
		if claims.Role != enum.AdminRole {
			res.FailWithMsg("权限错误", c)
			return
		}
		if model.Status != enum.ArticlePublished {
			res.FailWithMsg("管理员只能置顶已发布的文章", c)
			return
		}

		var userTopArticle models.UserTopArticle
		err = global.DB.Take(&userTopArticle, "user_id = ? and article_id = ?",
			claims.UserID, cr.ArticleID).Error
		if err != nil {
			global.DB.Create(&models.UserTopArticle{
				UserID:    claims.UserID,
				ArticleID: cr.ArticleID,
			})
			res.OkWithMsg("置顶文章成功", c)
			return
		}
		global.DB.Delete(&userTopArticle)
		res.OkWithMsg("取消置顶文章成功", c)
	}
}
