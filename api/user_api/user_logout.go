// api/user_api/user_logout.go
package user_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/service/redis_service/redis_jwt"
)

func (UserApi) LogoutView(c *gin.Context) {
	token := c.Request.Header.Get("token")
	redis_jwt.TokenBlack(token, redis_jwt.UserBlackType)
	res.OkWithMsg("注销成功", c)
}
