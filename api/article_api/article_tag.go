// api/article_api/article_tag.go
package article_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/models"
	"server/models/ctype"
	"server/models/enum"
	"server/utils"
	"server/utils/jwts"
)

func (ArticleApi) ArticleTagOptionsView(c *gin.Context) {
	claims := jwts.GetClaims(c)
	var articleList []models.Article
	global.DB.Find(&articleList, "user_id = ? and status = ? ", claims.UserID, enum.ArticlePublished)
	var tagList ctype.List
	for _, model := range articleList {
		tagList = append(tagList, model.Tags...)
	}
	tagList = utils.Unique(tagList)
	var list = make([]models.OptionResponse[string], 0)
	for _, s := range tagList {
		if s != "" {
			list = append(list, models.OptionResponse[string]{
				Label: s,
				Value: s,
			})
		}
	}
	res.OkWithData(list, c)
}
