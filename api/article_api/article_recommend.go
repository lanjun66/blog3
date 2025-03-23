// api/article_api/article_recommend.go
package article_api

import (
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
)

type ArticleRecommendResponse struct {
	ID        uint   `json:"id" gorm:"column:id"`
	Title     string `json:"title" gorm:"column:title"`
	LookCount int    `json:"look_count" gorm:"column:lookCount"`
}

func (ArticleApi) ArticleRecommendView(c *gin.Context) {
	cr := middleware.GetBind[common.PageInfo](c)
	var list = make([]ArticleRecommendResponse, 0)
	global.DB.Model(models.Article{}).
		Order("look_count desc").
		Where("date(created_at) = date(now())").
		Limit(cr.Limit).Select("id", "title", "look_count").
		Scan(&list)

	res.OkWithList(list, len(list), c)
}
