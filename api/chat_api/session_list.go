// api/chat_api/session_list.go
package chat_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/ctype/chat_msg"
	"server/models/enum/chat_msg_type"
	"server/models/enum/relationship_enum"
	"server/service/focus_service"
	"server/utils/jwts"
	"server/utils/sql"
	"time"
)

type SessionListRequest struct {
	common.PageInfo
}

type SessionTable struct {
	Su        uint   `gorm:"column:sU"`
	Ru        uint   `gorm:"column:rU"`
	MaxDate   string `gorm:"column:maxDate"`
	Count     int    `gorm:"column:c"`
	NewChatID uint   `gorm:"column:newChatID"`
}

type SessionListResponse struct {
	UserID       uint                           `json:"userID"`
	UserNickname string                         `json:"userNickname"`
	UserAvatar   string                         `json:"userAvatar"`
	Msg          chat_msg.ChatMsg               `json:"msg"`
	MsgType      chat_msg_type.MsgType          `json:"msgType"`
	NewMsgDate   time.Time                      `json:"newMsgDate"`
	Relation     relationship_enum.Relationship `json:"relation"`
}

func (ChatApi) SessionListView(c *gin.Context) {
	cr := middleware.GetBind[SessionListRequest](c)
	claims := jwts.GetClaims(c)
	var deletedIDList []uint
	global.DB.Model(models.UserChatAction{}).
		Where("user_id = ? and is_delete = ?", claims.UserID, true).
		Select("chat_id").Scan(&deletedIDList)
	query := global.DB.Where("")
	var _list []SessionTable
	var column = fmt.Sprintf("(select id from chats where ((send_user_id = sU and rev_user_id = rU) or (send_user_id = rU and rev_user_id = sU)) order by created_at desc limit 1) as newChatID")
	if len(deletedIDList) > 0 {
		query.Where("id not in ?", deletedIDList)
		column = fmt.Sprintf("(select id from chats where ((send_user_id = sU and rev_user_id = rU) or (send_user_id = rU and rev_user_id = sU)) and id not in %s order by created_at desc limit 1) as newChatID", sql.ConvertSliceSql(deletedIDList))
	}
	global.DB.Model(models.Chat{}).
		Select(
			"least(send_user_id, rev_user_id) as sU",
			"greatest(send_user_id, rev_user_id) as rU",
			"max(created_at) as maxDate",
			"count(*) as c",
			column,
		).
		Where(query).
		Where("(send_user_id = ? or rev_user_id = ?)", claims.UserID, claims.UserID).
		Group("least(send_user_id , rev_user_id)").
		Group("greatest(send_user_id , rev_user_id)").
		Order("maxDate desc").
		Limit(cr.GetLimit()).Offset(cr.GetOffset()).Scan(&_list)

	var count int
	global.DB.Select("count(*)").Table("(?) as x",
		global.DB.Model(models.Chat{}).
			Select("count(*)").
			Where("(send_user_id = ? or rev_user_id = ?)", claims.UserID, claims.UserID).
			Group("least(send_user_id , rev_user_id)").
			Group("greatest(send_user_id , rev_user_id)"),
	).Scan(&count)

	var userIDList []uint
	var chatIDList []uint
	for _, table := range _list {
		chatIDList = append(chatIDList, table.NewChatID)
		if table.Ru == claims.UserID {
			userIDList = append(userIDList, table.Su)
		}
		if table.Su == claims.UserID {
			userIDList = append(userIDList, table.Ru)
		}
	}

	var userList []models.User
	var chatList []models.Chat
	global.DB.Find(&userList, "id in ?", userIDList)
	global.DB.Find(&chatList, "id in ?", chatIDList)

	var userMap = map[uint]models.User{}
	for _, model := range userList {
		userMap[model.ID] = model
	}
	var chatMap = map[uint]models.Chat{}
	for _, model := range chatList {
		chatMap[model.ID] = model
	}
	relationMap := focus_service.CalUserPatchRelationShip(claims.UserID, userIDList)
	var list = make([]SessionListResponse, 0)
	for _, table := range _list {
		item := SessionListResponse{}
		if table.Ru == claims.UserID {
			item.UserID = table.Su
		}
		if table.Su == claims.UserID {
			item.UserID = table.Ru
		}

		item.UserNickname = userMap[item.UserID].Nickname
		item.UserAvatar = userMap[item.UserID].Avatar
		item.Msg = chatMap[table.NewChatID].Msg
		item.MsgType = chatMap[table.NewChatID].MsgType
		item.NewMsgDate = chatMap[table.NewChatID].CreatedAt
		item.Relation = relationMap[item.UserID]
		list = append(list, item)
	}
	res.OkWithList(list, count, c)
}
