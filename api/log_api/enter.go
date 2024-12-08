// api/log_api/enter.go
package log_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/models"
)

type LogApi struct {
}

type LogListRequest struct {
	Limit int    `form:"limit"`
	Page  int    `form:"page"`
	Key   string `form:"key"`
}

func (LogApi) LogListView(c *gin.Context) {
	// 分页查询 （精确匹配，模糊匹配）
	var cr LogListRequest
	if err := c.ShouldBind(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	var list []models.Log
	// 验证并设置默认分页值
	if cr.Page > 20 {
		cr.Page = 1
	}
	if cr.Page <= 0 {
		cr.Page = 1
	}
	if cr.Limit == 0 || cr.Limit > 100 {
		cr.Limit = 10
	}
	offset := (cr.Page - 1) * cr.Limit
	global.DB.Debug().Offset(offset).Limit(cr.Limit).Find(&list)
	var count int64
	global.DB.Debug().Model(&models.Log{}).Count(&count)
	res.OkWithList(list, int(count), c)
	return
}
