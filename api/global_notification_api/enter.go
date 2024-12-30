// api/global_notification_api/enter.go
package global_notification_api

import (
	"fmt"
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
	Type int8 `form:"type" binding:"required,oneof=1 2"` //  1用户 2管理员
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
		var modelList []models.UserGlobalNotification
		global.DB.Find(&modelList, "user_id = ?", claims.UserID)
		for _, m := range modelList {
			if m.IsDelete {
				msgIDList = append(msgIDList, m.NotificationID)
				continue
			}
			if m.IsRead {
				readMsgMap[m.NotificationID] = m.IsRead
			}
		}
		if len(msgIDList) > 0 {
			query = query.Where("id not in ?", msgIDList)
		}
	case 2:
		if claims.Role != enum.AdminRole {
			res.FailWithMsg("权限错误", c)
			return
		}
	}
	_list, count, _ := common.ListQuery(models.GlobalNotification{}, common.Options{
		PageInfo: cr.PageInfo,
		Likes:    []string{"title", "content"},
		Where:    query,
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

func (GlobalNotificationApi) RemoveAdminView(c *gin.Context) {
	cr := middleware.GetBind[models.RemoveRequest](c)
	var list []models.GlobalNotification
	global.DB.Find(&list, "id in ?", cr.IDList)

	if len(list) > 0 {
		global.DB.Delete(&list)
	}
	msg := fmt.Sprintf("删除%d条全局消息,成功%d个", len(cr.IDList), len(list))
	res.OkWithMsg(msg, c)
}

type UserMsgActionRequest struct {
	ID   uint `json:"id" binding:"required"`
	Type int8 `json:"type" binding:"required,oneof=1 2"` // 1读取 2删除
}

// UserMsgActionView 用户读取或者用户删除全局消息
func (GlobalNotificationApi) UserMsgActionView(c *gin.Context) {
	cr := middleware.GetBind[UserMsgActionRequest](c)
	var msg models.GlobalNotification
	err := global.DB.Take(&msg, cr.ID).Error
	if err != nil {
		res.FailWithMsg("消息不存在", c)
		return
	}
	claims := jwts.GetClaims(c)
	model := models.UserGlobalNotification{
		NotificationID: cr.ID,
		UserID:         claims.UserID,
	}
	m := "消息读取成功"
	if cr.Type == 1 {
		model.IsRead = true
	} else {
		model.IsDelete = true
		m = "消息删除成功"
	}

	// 看看之前是否操作
	var ugn models.UserGlobalNotification
	err = global.DB.Take(&ugn, "notification_id = ? and user_id = ?", cr.ID, claims.UserID).Error
	if err != nil {
		global.DB.Create(&model)
		res.OkWithMsg("消息读取成功", c)
		return
	}
	// 之前存在读取操作
	if ugn.IsDelete {
		res.FailWithMsg("消息已删除", c)
		return
	}
	if ugn.IsRead { // 如果删除操作，则进行更新
		if model.IsDelete {
			global.DB.Model(&ugn).Update("is_delete", true)
		}
	}
	res.OkWithMsg(m, c)
}
