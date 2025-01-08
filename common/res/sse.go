// common/res/sse.go
package res

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
)

func SSEOk(data any, c *gin.Context) {
	byteData, _ := json.Marshal(Response{
		Code: SuccessCode,
		Data: data,
		Msg:  "成功",
	})
	c.SSEvent("", string(byteData))
	c.Writer.Flush()
}

func SSEFail(msg string, c *gin.Context) {
	byteData, _ := json.Marshal(Response{
		Code: FailServiceCode,
		Data: map[string]any{},
		Msg:  msg,
	})
	c.SSEvent("", string(byteData))
	c.Writer.Flush()
}
