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
	"server/utils/jwts"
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
			byteData, _ := json.Marshal(res.Response{
				Code: 1002,
				Msg:  "版本错误",
			})
			conn.WriteMessage(websocket.TextMessage, byteData)
			continue
		}
		// 判断接收人不存在
		var revUser models.User
		err = global.DB.Take(&revUser, req.RevUserID).Error
		if err != nil {
			byteData, _ := json.Marshal(res.Response{
				Code: 1002,
				Msg:  "接收人不存在",
			})
			conn.WriteMessage(websocket.TextMessage, byteData)
			continue
		}
		// 消息接收人，看看在不在线，在线发消息给对方
		addrMap, ok := OnlineMap[req.RevUserID]
		if ok {
			// 发生给对方所有在线客户端
			for _, w := range addrMap {
				byteData, _ := json.Marshal(res.Response{
					Code: 0,
					Msg:  "成功",
					Data: ChatResponse{
						ChatListResponse: ChatListResponse{
							Chat: models.Chat{
								MsgType: req.MsgType,
								Msg:     req.Msg,
							},
						},
					},
				})
				w.WriteMessage(websocket.TextMessage, byteData)
			}
			// 给自己也发一份
			byteData, _ := json.Marshal(res.Response{
				Code: 0,
				Msg:  "成功",
				Data: ChatResponse{
					ChatListResponse: ChatListResponse{
						Chat: models.Chat{
							MsgType: req.MsgType,
							Msg:     req.Msg,
						},
					},
				},
			})
			conn.WriteMessage(websocket.TextMessage, byteData)
			continue
		}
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
