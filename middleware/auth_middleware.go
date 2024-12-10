// middleware/auth_middleware.go
package middleware

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/models/enum"
	"server/service/redis_service/redis_jwt"
	"server/utils/jwts"
)

// AuthMiddleware 用于验证用户的 JWT
// 如果验证失败，则中止请求并返回错误响应；
// 如果验证成功，则将解析后的用户信息存储到上下文中供后续处理使用。
func AuthMiddleware(c *gin.Context) {
	claims, err := jwts.ParseTokenByGin(c)
	if err != nil {
		res.FailWithError(err, c)
		// 使用 c.Abort() 确保验证失败时不会继续执行后续的处理逻辑；验证成功后，继续处理请求。
		c.Abort()
		return
	}
	blcType, ok := redis_jwt.HasTokenBlackByGin(c)
	if ok {
		res.FailWithMsg(blcType.Msg(), c)
		c.Abort()
		return
	}
	// 如果解析成功，将 Token 中的 claims（通常包括用户 ID、角色、过期时间等信息）存储到当前上下文中，键名为 "claims"。
	c.Set("claims", claims)
	return
}

// AdminMiddleware 在 AuthMiddleware 的基础上增加权限控制，
// 确保只有具有管理员权限的用户可以访问
func AdminMiddleware(c *gin.Context) {
	claims, err := jwts.ParseTokenByGin(c)
	if err != nil {
		res.FailWithError(err, c)
		c.Abort()
		return
	}
	if claims.Role != enum.AdminRole {
		res.FailWithMsg("权限错误", c)
		c.Abort()
		return
	}
	blcType, ok := redis_jwt.HasTokenBlackByGin(c)
	if ok {
		res.FailWithMsg(blcType.Msg(), c)
		c.Abort()
		return
	}
	c.Set("claims", claims)
	return
}
