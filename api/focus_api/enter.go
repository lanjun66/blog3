// api/focus_api/enter.go
package focus_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/utils/jwts"
)

type FocusApi struct{}

type FocusUserRequest struct {
	FocusUserID uint `json:"focusUserID" binding:"required"`
}

// FocusUserView登陆人关注用户
func (FocusApi) FocusUserView(c *gin.Context) {
	cr := middleware.GetBind[FocusUserRequest](c)
	claims := jwts.GetClaims(c)
	if cr.FocusUserID == claims.UserID {
		res.FailWithMsg("您时刻都在关注自己", c)
		return
	}
	var user models.User
	err := global.DB.Take(&user, cr.FocusUserID).Error
	if err != nil {
		res.FailWithMsg("关注用户不存在", c)
		return
	}
	// 查之前是否已经关注过他
	var focus models.UserFocus
	err = global.DB.Take(&focus, "user_id = ? and focus_user_id = ?", claims.UserID, cr.FocusUserID).Error
	if err == nil {
		res.FailWithMsg("请勿重复关注", c)
		return
	}
	// 关注
	global.DB.Create(&models.UserFocus{
		UserID:      claims.UserID,
		FocusUserID: cr.FocusUserID,
	})
	res.OkWithMsg("关注成功", c)
	return
}
