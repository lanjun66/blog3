// api/data_api/article_data.go
package data_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/models"
	"server/models/enum"
	"time"
)

type ArticleDataResponse struct {
	GrowthRate int      `json:"growthRate"`
	GrowthNum  int      `json:"growthNum"`
	CountList  []int    `json:"countList"`
	DateList   []string `json:"dateList"`
}

func (DataApi) ArticleDataView(c *gin.Context) {
	now := time.Now()
	before7 := now.AddDate(0, 0, -7)
	// 查询7天内的文章
	var articleList []models.Article
	global.DB.Find(&articleList,
		"created_at >= ? and created_at <= ? and status = ?",
		before7.Format("2006-01-02")+"00:00:00",
		now.Format("2006-01-02 15:04:05"),
		enum.ArticlePublished,
	)
	var dateMap = map[string]int{}
	for _, model := range articleList {
		date := model.CreatedAt.Format("2006-01-02")
		count, ok := dateMap[date]
		if !ok {
			dateMap[date] = 1
			continue
		}
		dateMap[date] = count + 1
	}
	response := ArticleDataResponse{}
	for i := 0; i < 7; i++ {
		date := before7.AddDate(0, 0, i+1)
		dateS := date.Format("2006-01-02")
		count, _ := dateMap[dateS]
		response.CountList = append(response.CountList, count)
		response.DateList = append(response.DateList, dateS)
	}

	// 算增长，找到最后一个和最后一个前一个
	response.GrowthNum = response.CountList[6] - response.CountList[5]
	response.GrowthRate = int(float64(response.GrowthNum) / float64(response.CountList[5]) * 100)
	res.OkWithData(response, c)
}
