// common/res/ws.go
package res

import (
	"encoding/json"
	"github.com/gorilla/websocket"
)

func SendConnFailWithMsg(msg string, conn *websocket.Conn) {
	data := Response{FailValidCode, empty, msg}
	byteData, _ := json.Marshal(data)
	conn.WriteMessage(websocket.TextMessage, byteData)
}

func SendConnOkWithMsg(data any, conn *websocket.Conn) {
	data1 := Response{SuccessCode, data, "成功"}
	byteData, _ := json.Marshal(data1)
	conn.WriteMessage(websocket.TextMessage, byteData)
}

func SendMsg(onlineMap map[uint]map[string]*websocket.Conn, userID uint, data any) {
	addrMap, ok := onlineMap[userID]
	if !ok {
		return
	}
	data1 := Response{SuccessCode, data, "成功"}
	byteData, _ := json.Marshal(data1)
	for _, conn := range addrMap {
		conn.WriteMessage(websocket.TextMessage, byteData)
	}
}
