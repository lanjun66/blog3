// api/data_api/sum.go
package data_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/models"
	"server/models/enum"
	"server/service/redis_service/redis_site"
)

type SumResponse struct {
	FlowCount     int   `json:"flowCount"`
	UserCount     int64 `json:"userCount"`
	ArticleCount  int64 `json:"articleCount"`
	MessageCount  int64 `json:"messageCount"`
	CommentCount  int64 `json:"commentCount"`
	NewLoginCount int64 `json:"newLoginCount"`
	NewSignCount  int64 `json:"newSignCount"`
}

func (DataApi) SumView(c *gin.Context) {
	var data SumResponse
	data.FlowCount = redis_site.GetFlow()
	global.DB.Model(models.User{}).Count(&data.UserCount)
	global.DB.Model(models.Article{}).Where("status = ?", enum.ArticlePublished).Count(&data.ArticleCount)
	global.DB.Model(models.Chat{}).Count(&data.MessageCount)
	global.DB.Model(models.Comment{}).Count(&data.CommentCount)
	global.DB.Model(models.UserLogin{}).Where("date(created_at) = date(now())").Count(&data.NewLoginCount)
	global.DB.Model(models.User{}).Where("date(created_at) = date(now())").Count(&data.NewSignCount)
	res.OkWithData(data, c)
}
