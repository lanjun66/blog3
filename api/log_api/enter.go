// api/log_api/enter.go
package log_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/models"
	"server/models/enum"
	"server/service/log_service"
)

type LogApi struct {
}

type LogListRequest struct {
	common.PageInfo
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
	list, count, err := common.ListQuery(models.Log{
		LogType:     cr.LogType,
		Level:       cr.Level,
		UserID:      cr.UserID,
		IP:          cr.IP,
		ServiceName: cr.ServiceName,
		LoginStatus: cr.LoginStatus,
	}, common.Options{
		PageInfo:     cr.PageInfo,
		Likes:        []string{"title"},
		Preloads:     []string{"User"},
		DefaultOrder: "created_at desc",
	})
	if err != nil {
		res.FailWithError(err, c)
	}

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

func (LogApi) LogReadView(c *gin.Context) {
	var cr models.IDRequest
	if err := c.ShouldBindUri(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}

	//fmt.Printf("Received ID: %d\n", cr.ID)
	var log models.Log
	if err := global.DB.Take(&log, cr.ID).Error; err != nil {
		res.FailWithMsg("日志不存在", c)
		return
	}
	if !log.IsRead {
		global.DB.Model(&log).Update("is_read", true)
	}
	res.OkWithMsg("日志读取成功", c)
}

func (LogApi) LogRemoveView(c *gin.Context) {
	var cr models.RemoveRequest
	if err := c.ShouldBindJSON(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	log := log_service.GetLog(c)
	log.ShowRequest()
	log.ShowResponse()
	var logList []models.Log
	global.DB.Find(&logList, "id in ? ", cr.IDList)
	if len(logList) > 0 {
		global.DB.Delete(&logList)
	}
	msg := fmt.Sprintf("日志删除成功，共删除%d条", len(logList))
	res.OkWithMsg(msg, c)
}
