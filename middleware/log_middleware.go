// middleware/log_middleware.go
package middleware

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"net/http"
	"server/service/log_service"
)

type ResponseWriter struct {
	gin.ResponseWriter
	Body []byte
	Head http.Header
}

func (w *ResponseWriter) Header() http.Header {
	return w.Head
}

func (rw *ResponseWriter) Write(b []byte) (int, error) {
	rw.Body = append(rw.Body, b...)
	return rw.ResponseWriter.Write(b)
}

func LogMiddleware(c *gin.Context) {
	log := log_service.NewActionLog(c)
	// 请求中间件
	log.SetRequest(c)
	c.Set("log", log)
	if c.Request.URL.Path == "/api/ai/article" {
		c.Next()
		log.MiddleWareSave()
		return
	}
	res := &ResponseWriter{
		ResponseWriter: c.Writer,
		Head:           make(http.Header),
	}
	c.Writer = res
	c.Next()
	// 响应中间件
	fmt.Println(res.Head)
	log.SetResponse(res.Body)
	log.SetResponseHeader(res.Head)
	log.MiddleWareSave()
}
