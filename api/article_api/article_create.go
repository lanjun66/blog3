// api/article_api/article_create.go
package article_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/ctype"
	"server/models/enum"
	"server/utils/jwts"
	"server/utils/markdown"
	"server/utils/xss"
)

type ArticleCreateRequest struct {
	Title       string             `json:"title" binding:"required"`
	Abstract    string             `json:"abstract"`
	Content     string             `json:"content" binding:"required"`
	CategoryID  *uint              `json:"categoryID"`
	Tags        ctype.List         `json:"tags"`
	Cover       string             `json:"cover"`
	OpenComment bool               `json:"openComment"`
	Status      enum.ArticleStatus `json:"status" binding:"required,oneof=1 2"`
}

func (ArticleApi) ArticleCreate(c *gin.Context) {
	cr := middleware.GetBind[ArticleCreateRequest](c)
	user, err := jwts.GetClaims(c).GetUser()
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}
	if global.Config.Site.SiteInfo.Mode == 2 {
		if user.Role != enum.AdminRole {
			res.FailWithMsg("博客模式下，普通用户不能创建文章", c)
			return
		}
	}
	// 判断分类id是否自己创建
	var category models.Category
	if cr.CategoryID != nil {
		err = global.DB.Take(&category, "*id = ? and user_id = ?", *cr.CategoryID, user.ID).Error
		if err != nil {
			res.FailWithMsg("文章分类不存在", c)
			return
		}
	}
	// 文章正文xss注入
	cr.Content = xss.XssFilter(cr.Content)
	// 不传简介，从正文取30个字符
	if cr.Abstract == "" {
		abs, err := markdown.ExtractContent(cr.Content, 100)
		if err != nil {
			res.FailWithMsg("正文解析错误", c)
			return
		}
		cr.Abstract = abs
	}
	var article = models.Article{
		Title:       cr.Title,
		Abstract:    cr.Abstract,
		Content:     cr.Content,
		UserID:      user.ID,
		Tags:        cr.Tags,
		Cover:       cr.Cover,
		OpenComment: cr.OpenComment,
		CategoryID:  cr.CategoryID,
		Status:      cr.Status,
	}
	if cr.Status == enum.ArticleExamine && global.Config.Site.Article.NoExamine {
		article.Status = enum.ArticlePublished
	}

	err = global.DB.Create(&article).Error
	if err != nil {
		res.FailWithMsg("文章创建失败", c)
		return
	}
	res.OkWithMsg("文章创建成功", c)
}
