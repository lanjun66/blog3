// api/article_api/article_category.go
package article_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/utils/jwts"
)

type CategoryCreateRequest struct {
	ID    uint   `json:"id"`
	Title string `json:"title" binding:"required,max=32"`
}

func (ArticleApi) CategoryCreateView(c *gin.Context) {
	cr := middleware.GetBind[CategoryCreateRequest](c)
	claims := jwts.GetClaims(c)
	var model models.Category
	if cr.ID == 0 {
		// 创建
		err := global.DB.Take(&model, "id = ? and title = ? ", claims.UserID, cr.Title).Error
		if err == nil {
			res.FailWithMsg("分类名称重复", c)
			return
		}
		err = global.DB.Create(&models.Category{
			Title:  cr.Title,
			UserID: claims.UserID,
		}).Error
		if err != nil {
			res.FailWithMsg("创建分类失败", c)
			return
		}
		res.OkWithMsg("创建分类成功", c)
		return
	}
	// 编辑
	err := global.DB.Take(&model, "id = ? and id = ? ", claims.UserID, cr.ID).Error
	if err != nil {
		res.FailWithMsg("分类不存在", c)
		return
	}
	err = global.DB.Model(&model).Update("title", cr.Title).Error
	if err != nil {
		res.FailWithMsg("更新分类失败", c)
		return
	}
	res.OkWithMsg("更新分类成功", c)
	return
}
