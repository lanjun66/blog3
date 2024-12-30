// api/global_notification_api/enter.go
package global_notification_api

import (
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/utils/jwts"
)

type GlobalNotificationApi struct{}

type CreateRequest struct {
	Title   string `json:"title" binding:"required"`
	Icon    string `json:"icon"`
	Content string `json:"content" binding:"required"`
	Href    string `json:"href"` //用户点击消息，然后进行跳转
}

func (GlobalNotificationApi) CreateView(c *gin.Context) {
	cr := middleware.GetBind[CreateRequest](c)
	var model models.GlobalNotification
	err := global.DB.Take(&model, "title = ?", cr.Title).Error
	if err == nil {
		res.FailWithMsg("全局消息名称重复", c)
		return
	}
	err = global.DB.Create(&models.GlobalNotification{
		Title:   cr.Title,
		Icon:    cr.Icon,
		Content: cr.Content,
		Href:    cr.Href,
	}).Error
	if err != nil {
		res.FailWithMsg("全局消息创建失败", c)
		return
	}
	res.OkWithMsg("全局消息创建成功", c)
}

type ListRequest struct {
	common.PageInfo
	Type int8 `json:"type" binding:"required,oneof=1 2"` //  1用户 2管理员
}

type ListResponse struct {
	models.GlobalNotification
	IsRead bool `json:"isRead"`
}

func (GlobalNotificationApi) ListView(c *gin.Context) {
	cr := middleware.GetBind[ListRequest](c)
	claims := jwts.GetClaims(c)
	readMsgMap := map[uint]bool{}
	query := global.DB.Where("")
	var msgIDList []uint
	switch cr.Type {
	case 1: // 用户可见的
		var model []models.UserGlobalNotification
		global.DB.Find(&model, "user_id = ? and is_delete = ?", claims.UserID, false)
		for _, m := range model {
			readMsgMap[m.NotificationID] = m.IsRead
			msgIDList = append(msgIDList, m.ID)
		}
		query = query.Where("id in ?", msgIDList)
	case 2:
		if claims.Role != enum.AdminRole {
			res.FailWithMsg("权限错误", c)
			return
		}
	}
	_list, count, _ := common.ListQuery(models.GlobalNotification{}, common.Options{
		PageInfo: cr.PageInfo,
		Likes:    []string{"title", "content"},
	})
	list := make([]ListResponse, 0)
	for _, l := range _list {
		list = append(list, ListResponse{
			GlobalNotification: l,
			IsRead:             readMsgMap[l.ID],
		})
	}
	res.OkWithList(list, count, c)
}
