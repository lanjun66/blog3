// api/data_api/growth_data.go
package data_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"strings"
	"time"
)

type GrowthDataRequest struct {
	Type int8 `form:"type" binding:"required,oneof=1 2 3"`
}

type GrowthResponse struct {
	GrowthRate int      `json:"growthRate"`
	GrowthNum  int      `json:"growthNum"`
	CountList  []int    `json:"countList"`
	DateList   []string `json:"dateList"`
}

func (DataApi) GrowthDataView(c *gin.Context) {
	cr := middleware.GetBind[GrowthDataRequest](c)
	now := time.Now()
	before7 := now.AddDate(0, 0, -7)
	type Table struct {
		Date  string `gorm:"column:date"`
		Count int    `gorm:"column:count"`
	}
	var dataList []Table
	switch cr.Type {
	case 1:
		global.DB.Model(models.SiteFlow{}).Where("created_at >= ? and created_at <= ?",
			before7.Format("2006-01-02")+"00:00:00",
			now.Format("2006-01-02 15:04:05")).
			Select("date(created_at) as date", "sum(count) as count").
			Group("date").Scan(&dataList)
	case 2:
		global.DB.Model(models.Article{}).Where("created_at >= ? and created_at <= ? and status = ?",
			before7.Format("2006-01-02")+"00:00:00",
			now.Format("2006-01-02 15:04:05"),
			enum.ArticlePublished).
			Select("date(created_at) as date", "count(id) as count").
			Group("date").Scan(&dataList)
	case 3:
		global.DB.Model(models.User{}).Where("created_at >= ? and created_at <= ?",
			before7.Format("2006-01-02")+"00:00:00",
			now.Format("2006-01-02 15:04:05")).
			Select("date(created_at) as date", "count(id) as count").
			Group("date").Scan(&dataList)
	}
	var dateMap = map[string]int{}
	for _, model := range dataList {
		date := strings.Split(model.Date, "T")[0]
		dateMap[date] = model.Count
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
	if response.CountList[5] == 0 {
		response.GrowthRate = 100
	} else {
		response.GrowthRate = int(float64(response.GrowthNum) / float64(response.CountList[5]) * 100)
	}
	res.OkWithData(response, c)
}
