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

func (DataApi) ArticleYearDataView(c *gin.Context) {
	now := time.Now()
	before1year := now.AddDate(0, -12, 0)
	// 查询一年前的文章
	var dataList []Table
	global.DB.Model(models.Article{}).Where("created_at >= ? and created_at <= ? and status = ?",
		before1year.Format("2006-01-02")+"00:00:00",
		now.Format("2006-01-02 15:04:05"),
		enum.ArticlePublished).
		Select("month(created_at) as date", "count(id) as count").
		Group("date").Scan(&dataList)
	var dateMap = map[string]int{}
	for _, model := range dataList {
		date := model.Date
		dateMap[date] = model.Count
	}
	response := ArticleDataResponse{}
	for i := 0; i < 12; i++ {
		date := before1year.AddDate(0, i+1, 0)
		dateS := date.Format("1")
		count, _ := dateMap[dateS]
		response.CountList = append(response.CountList, count)
		response.DateList = append(response.DateList, date.Format("2006-01"))
	}

	// 算增长，找到最后一个和最后一个前一个
	response.GrowthNum = response.CountList[11] - response.CountList[10]
	if response.CountList[10] == 0 {
		response.GrowthRate = 100
	} else {
		response.GrowthRate = int(float64(response.GrowthNum) / float64(response.CountList[10]) * 100)
	}
	res.OkWithData(response, c)
}
