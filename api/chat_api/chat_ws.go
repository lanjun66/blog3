// api/chat_api/chat_ws.go
package chat_api

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
	"server/common/res"
	"server/global"
	"server/models"
	"server/models/enum/chat_msg_type"
	"server/models/enum/relationship_enum"
	"server/service/focus_service"
	"server/utils/jwts"
	"server/utils/xss"
)

var UP = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

var OnlineMap = map[uint]map[string]*websocket.Conn{}

func (ChatApi) ChatView(c *gin.Context) {
	claims, err := jwts.ParseTokenByGin(c)
	if err != nil || claims == nil {
		res.FailWithMsg("请登录", c)
		return
	}
	conn, err := UP.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logrus.Errorf("ws升级失败%v", err)
		return
	}
	userID := claims.UserID
	var user models.User
	err = global.DB.Take(&user, userID).Error
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}
	addr := conn.RemoteAddr().String()
	addrMap, ok := OnlineMap[userID]
	if !ok {
		OnlineMap[userID] = map[string]*websocket.Conn{
			addr: conn,
		}
	} else {
		_, ok1 := addrMap[addr]
		if !ok1 {
			OnlineMap[userID][addr] = conn
		}
	}
	fmt.Println("进入", OnlineMap)
	for {
		// 消息类型，消息，错误
		_, p, err1 := conn.ReadMessage()
		if err1 != nil {
			// 一般客户端断开  websocket: close 1005 (no status)
			fmt.Println(err1)
			break
		}
		var req ChatRequest
		err2 := json.Unmarshal(p, &req)
		if err2 != nil {
			res.SendConnFailWithMsg("参数错误", conn)
			continue
		}
		// 判断接收人不存在
		var revUser models.User
		err = global.DB.Take(&revUser, req.RevUserID).Error
		if err != nil {
			res.SendConnFailWithMsg("接收人不存在", conn)
			continue
		}
		// 具体消息类型的处理
		switch req.MsgType {
		case chat_msg_type.TextMsgType:
			if req.Msg.TextMsg == nil || req.Msg.TextMsg.Content == "" {
				res.SendConnFailWithMsg("文本消息内容为空", conn)
				continue
			}
		case chat_msg_type.ImageMsgType:
			if req.Msg.ImageMsg == nil || req.Msg.ImageMsg.Src == "" {
				res.SendConnFailWithMsg("图片为空", conn)
				continue
			}
		case chat_msg_type.MarkdownMsgType:
			if req.Msg.MarkdownMsg == nil || req.Msg.MarkdownMsg.Content == "" {
				res.SendConnFailWithMsg("Markdown内容为空", conn)
				continue
			}
			// 对markdown消息过滤
			req.Msg.MarkdownMsg.Content = xss.XssFilter(req.Msg.MarkdownMsg.Content)
		default:
			res.SendConnFailWithMsg("不支持的消息类型", conn)
			continue
		}

		// 判断你与好友的关系
		// 好友每天能聊天
		// 已关注和粉丝如果未能回复，每天只能聊一次，对方未回，只能发三条
		// 陌生人，若对方打开陌生人私信才能聊天
		relation := focus_service.CalUserRelationShip(userID, req.RevUserID)
		switch relation {
		case relationship_enum.RelationStranger: // 陌生人
			var revUserMsgConf models.UserMessageConf
			err = global.DB.Take(&revUserMsgConf, "user_id = ?", revUser.ID).Error
			if err != nil {
				res.SendConnFailWithMsg("接收人隐私设置不存在", conn)
				continue
			}
			if !revUserMsgConf.PublicPrivateChat {
				res.SendConnFailWithMsg("对方未开启陌生人私聊", conn)
				continue
			}
		case relationship_enum.RelationFocus, relationship_enum.RelationFans:
			// 今天对方如果没有回复，那么只能发一条
			var chatList []models.Chat
			global.DB.Find(&chatList, "date(created_at) = date (now()) and ((send_user_id = ? and rev_user_id = ?) or (send_user_id = ? and rev_user_id = ?))",
				userID, req.RevUserID, req.RevUserID, userID)
			// 统计我发和对方发的消息
			var sendChatCount, revChatCount int
			for _, model := range chatList {
				if model.SendUserID == userID {
					sendChatCount++
				}
				if model.RevUserID == userID {
					revChatCount++
				}
			}
			if sendChatCount > 1 && revChatCount == 0 {
				res.SendConnFailWithMsg("对方未回复，每天只能发一条消息哦~", conn)
				continue
			}
		}
		// 先落库
		model := models.Chat{
			SendUserID: claims.UserID,
			RevUserID:  revUser.ID,
			MsgType:    req.MsgType,
			Msg:        req.Msg,
		}
		err = global.DB.Create(&model).Error
		if err != nil {
			res.SendConnFailWithMsg("消息发送失败", conn)
			continue
		}
		// 消息接收人，看看在不在线，在线发消息给对方
		item := ChatResponse{
			ChatListResponse: ChatListResponse{
				Chat:             model,
				SendUserNickname: user.Nickname,
				SendUserAvatar:   user.Avatar,
				RevUserNickname:  revUser.Nickname,
				RevUserAvatar:    user.Avatar,
			},
		}
		res.SendMsg(OnlineMap, req.RevUserID, item)
		item.IsMe = true
		res.SendConnOkWithMsg(item, conn)
	}
	defer conn.Close()
	addrMap2, ok2 := OnlineMap[userID]
	if ok2 {
		_, ok3 := addrMap2[addr]
		if ok3 {
			delete(OnlineMap[userID], addr)
		}
		if len(addrMap2) == 0 {
			delete(OnlineMap, userID)
		}
	}
	fmt.Println("离开", OnlineMap)
}
