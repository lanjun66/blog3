// api/article_api/article_update.go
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

type ArticleUpdateRequest struct {
	ID          uint               `json:"id" binding:"required"`
	Title       string             `json:"title" binding:"required"`
	Abstract    string             `json:"abstract"`
	Content     string             `json:"content" binding:"required"`
	CategoryID  *uint              `json:"categoryID"`
	Tags        ctype.List         `json:"tags"`
	Cover       string             `json:"cover"`
	OpenComment bool               `json:"openComment"`
	Status      enum.ArticleStatus `json:"status" binding:"required,oneof=1 2"`
}

func (ArticleApi) ArticleUpdate(c *gin.Context) {
	cr := middleware.GetBind[ArticleUpdateRequest](c)
	user, err := jwts.GetClaims(c).GetUser()
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}
	if global.Config.Site.SiteInfo.Mode == 2 {
		if user.Role != enum.AdminRole {
			res.FailWithMsg("博客模式下，普通用户不能更新文章", c)
			return
		}
	}
	// 找文章
	var article models.Article
	err = global.DB.Take(&article, cr.ID).Error
	if err != nil {
		res.FailWithMsg("文章不存在", c)
		return
	}
	// 更新文章必须是自己的
	if article.UserID != user.ID {
		res.FailWithMsg("只能更新自己文章", c)
		return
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
	mps := map[string]any{
		"title":        cr.Title,
		"abstract":     cr.Abstract,
		"content":      cr.Content,
		"category_id":  cr.CategoryID,
		"tags":         cr.Tags,
		"cover":        cr.Cover,
		"open_comment": cr.OpenComment,
		"status":       cr.Status,
	}
	if article.Status == enum.ArticlePublished && !global.Config.Site.Article.NoExamine {
		// 如果已发布文章，进行编辑，要么改为待审核
		mps["status"] = enum.ArticleExamine
	}
	err = global.DB.Model(&article).Updates(mps).Error
	if err != nil {
		res.FailWithMsg("更新失败", c)
		return
	}
	res.OkWithMsg("文章更新成功", c)
}
