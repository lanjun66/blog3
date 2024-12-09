// api/log_api/enter.go
package log_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/models"
	"server/models/enum"
)

type LogApi struct {
}

type LogListRequest struct {
	Limit       int               `form:"limit"`
	Page        int               `form:"page"`
	Key         string            `form:"key"`
	LogType     enum.LogType      `form:"logType"` // 日志类型 1 2 3
	Level       enum.LogLevelType `form:"level"`   // 日志级别 1 2 3
	UserID      uint              `form:"userID"`  // 用户id
	IP          string            `form:"ip"`
	LoginStatus bool              `form:"loginStatus"` // 登录状态
	ServiceName string            `form:"serviceName"`
}

type LogListResponse struct {
	models.Log
	UserNickname string `json:"userNickname"`
	UserAvatar   string `json:"userAvatar"`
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
	model := models.Log{
		LogType:     cr.LogType,
		Level:       cr.Level,
		UserID:      cr.UserID,
		IP:          cr.IP,
		ServiceName: cr.ServiceName,
		LoginStatus: cr.LoginStatus,
	}
	like := global.DB.Where("title like ?", "%"+cr.Key+"%")
	global.DB.Preload("User").Debug().Where(like).Where(model).Offset(offset).Limit(cr.Limit).Find(&list)
	var count int64
	global.DB.Debug().Where(like).Where(model).Model(&models.Log{}).Count(&count)
	var _list = make([]LogListResponse, 0)
	for _, log := range list {
		_list = append(_list, LogListResponse{
			Log:          log,
			UserNickname: log.User.Nickname,
			UserAvatar:   log.User.Avatar,
		})
	}
	res.OkWithList(_list, int(count), c)
	return
}
