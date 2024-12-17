// api/user_api/user_login_list.go
package user_api

import (
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/models"
	"server/utils/jwts"
	"time"
)

type UserLoginListRequest struct {
	common.PageInfo
	UserID    uint   `form:"userID" json:"userID"`
	IP        string `form:"ip" json:"ip"`
	Addr      string `form:"addr" json:"addr"`
	StartTime string `form:"startTime" json:"startTime"` // 起止时间 年月日
	EndTime   string `form:"endTime" json:"endTime"`
	Type      int8   `form:"type" json:"type" binding:"required,oneof=1 2" ` // 1.用户：只能查自己 2.管理员：能查全部
}

type UserLoginListResponse struct {
	models.UserLogin
	UserNickname string `json:"userNickname,omitempty"`
	UserAvatar   string `json:"userAvatar,omitempty"`
}

func (UserApi) UserLoginListView(c *gin.Context) {
	var cr UserLoginListRequest
	err := c.ShouldBind(&cr)
	if err != nil {
		res.FailWithError(err, c)
		return
	}
	claims := jwts.GetClaims(c)
	if cr.Type == 1 {
		cr.UserID = claims.UserID
	}
	var query = global.DB.Where("")
	if cr.StartTime != "" {
		_, err = time.Parse("2006-01-02 15:04:05", cr.StartTime)
		if err != nil {
			res.FailWithMsg("开始时间格式错误", c)
			return
		}
		query.Where("created_at >= ?", cr.StartTime)
	}
	if cr.EndTime != "" {
		_, err = time.Parse("2006-01-02 15:04:05", cr.EndTime)
		if err != nil {
			res.FailWithMsg("结束时间格式错误", c)
			return
		}
		query.Where("created_at <= ?", cr.EndTime)
	}
	var preloads []string
	if cr.Type == 2 {
		preloads = []string{"User"}
	}
	_list, count, _ := common.ListQuery(models.UserLogin{
		UserID: cr.UserID,
		IP:     cr.IP,
		Addr:   cr.Addr,
	}, common.Options{
		PageInfo: cr.PageInfo,
		Where:    query,
		Preloads: preloads,
	})
	var list []UserLoginListResponse
	for _, model := range _list {
		list = append(list, UserLoginListResponse{
			UserLogin:    model,
			UserNickname: model.User.Nickname,
			UserAvatar:   model.User.Avatar,
		})
	}
	res.OkWithList(list, count, c)
}
