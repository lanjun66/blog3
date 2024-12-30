// api/focus_api/enter.go
package focus_api

import (
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/utils/jwts"
	"time"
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

type FocusUserListRequest struct {
	common.PageInfo
	FocusUserID uint `json:"focusUserID"`
}
type FocusUserListResponse struct {
	FocusUserID       uint      `json:"focusUserID"`
	FocusUserNickname string    `json:"focusUserNickname"`
	FocusUserAvatar   string    `json:"focusUserAvatar"`
	FocusUserAbstract string    `json:"focusUserAbstract"`
	CreatedAt         time.Time `json:"createdAt"`
}

func (FocusApi) FocusUserListView(c *gin.Context) {
	cr := middleware.GetBind[FocusUserListRequest](c)
	claims := jwts.GetClaims(c)
	_list, count, _ := common.ListQuery(models.UserFocus{
		FocusUserID: cr.FocusUserID,
		UserID:      claims.UserID,
	}, common.Options{
		PageInfo: cr.PageInfo,
		Preloads: []string{"FocusUser"},
	})

	var list = make([]FocusUserListResponse, 0)
	for _, model := range _list {
		list = append(list, FocusUserListResponse{
			FocusUserID:       model.FocusUserID,
			FocusUserNickname: model.FocusUser.Nickname,
			FocusUserAvatar:   model.FocusUser.Avatar,
			FocusUserAbstract: model.FocusUser.Abstract,
			CreatedAt:         model.CreatedAt,
		})
	}
	res.OkWithList(list, count, c)
}
