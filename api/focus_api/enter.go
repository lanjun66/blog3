// api/focus_api/enter.go
package focus_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum/relationship_enum"
	"server/service/focus_service"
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
	FocusUserID uint `form:"focusUserID"`
	UserID      uint `form:"userID"` //用户ID 查询别人关注
}
type UserListResponse struct {
	UserID       uint                           `json:"userID"`
	UserNickname string                         `json:"userNickname"`
	UserAvatar   string                         `json:"userAvatar"`
	UserAbstract string                         `json:"userAbstract"`
	Relationship relationship_enum.Relationship `json:"relationship"`
	CreatedAt    time.Time                      `json:"createdAt"`
}

func (FocusApi) FocusUserListView(c *gin.Context) {
	cr := middleware.GetBind[FocusUserListRequest](c)
	claims, err := jwts.ParseTokenByGin(c)

	if cr.UserID != 0 {
		// 传用户id,查这个人关注的用户列表
		var userConf models.UserConf
		err1 := global.DB.Take(&userConf, "user_id = ?", cr.UserID).Error
		if err1 != nil {
			res.FailWithMsg("用户配置信息不存在", c)
			return
		}
		if !userConf.PublicFollow {
			res.FailWithMsg("此用户未公开我的关注", c)
			return
		}
		// 如果没登录，不允许查第二页
		if err != nil || claims == nil {
			if cr.Limit > 10 || cr.Page > 1 {
				res.FailWithMsg("未登录用户只显示第一页", c)
				return
			}
		}
	} else {
		if err != nil || claims == nil {
			res.FailWithMsg("请登录", c)
			return
		}
		cr.UserID = claims.UserID
	}
	query := global.DB.Where("")
	if cr.Key != "" { // 模糊匹配用户
		var userIDList []uint
		global.DB.Model(&models.User{}).
			Where("nickname like ?", fmt.Sprintf("%%%s%%", cr.Key)).
			Select("id").Scan(&userIDList)
		if len(userIDList) > 0 {
			query.Where("focus_user_id in ?", userIDList)
		}
	}
	_list, count, _ := common.ListQuery(models.UserFocus{
		FocusUserID: cr.FocusUserID,
		UserID:      cr.UserID,
	}, common.Options{
		PageInfo: cr.PageInfo,
		Preloads: []string{"FocusUser"},
		Where:    query,
	})

	var m = map[uint]relationship_enum.Relationship{}
	if err == nil && claims != nil {
		var userIDList []uint
		for _, i2 := range _list {
			userIDList = append(userIDList, i2.FocusUserID)
		}
		m = focus_service.CalUserPatchRelationShip(claims.UserID, userIDList)
	}

	var list = make([]UserListResponse, 0)
	for _, model := range _list {
		list = append(list, UserListResponse{
			UserID:       model.FocusUserID,
			UserNickname: model.FocusUser.Nickname,
			UserAvatar:   model.FocusUser.Avatar,
			UserAbstract: model.FocusUser.Abstract,
			Relationship: m[model.FocusUserID],
			CreatedAt:    model.CreatedAt,
		})
	}
	res.OkWithList(list, count, c)
}

// FansUserListView 查询粉丝列表
func (FocusApi) FansUserListView(c *gin.Context) {
	cr := middleware.GetBind[FocusUserListRequest](c)
	claims, err := jwts.ParseTokenByGin(c)

	if cr.UserID != 0 {
		// 传用户id,查这个人的粉丝列表
		var userConf models.UserConf
		err1 := global.DB.Take(&userConf, "user_id = ?", cr.UserID).Error
		if err1 != nil {
			res.FailWithMsg("用户配置信息不存在", c)
			return
		}
		if !userConf.PublicFans {
			res.FailWithMsg("此用户未公开我的粉丝", c)
			return
		}
		// 如果没登录，不允许查第二页
		if err != nil || claims == nil {
			if cr.Limit > 10 || cr.Page > 1 {
				res.FailWithMsg("未登录用户只显示第一页", c)
				return
			}
		}
	} else {
		if err != nil || claims == nil {
			res.FailWithMsg("请登录", c)
			return
		}
		cr.UserID = claims.UserID
	}

	query := global.DB.Where("")
	if cr.Key != "" { // 模糊匹配用户
		var userIDList []uint
		global.DB.Model(&models.User{}).
			Where("nickname like ?", fmt.Sprintf("%%%s%%", cr.Key)).
			Select("id").Scan(&userIDList)
		if len(userIDList) > 0 {
			query.Where("user_id in ?", userIDList)
		}
	}

	_list, count, _ := common.ListQuery(models.UserFocus{
		FocusUserID: cr.UserID,
		UserID:      cr.FocusUserID,
	}, common.Options{
		PageInfo: cr.PageInfo,
		Preloads: []string{"User"},
		Where:    query,
	})

	var m = map[uint]relationship_enum.Relationship{}
	if err == nil && claims != nil {
		var userIDList []uint
		for _, i2 := range _list {
			userIDList = append(userIDList, i2.UserID)
		}
		m = focus_service.CalUserPatchRelationShip(cr.UserID, userIDList)
	}

	var list = make([]UserListResponse, 0)
	for _, model := range _list {
		list = append(list, UserListResponse{
			UserID:       model.UserID,
			UserNickname: model.User.Nickname,
			UserAvatar:   model.User.Avatar,
			UserAbstract: model.User.Abstract,
			CreatedAt:    model.CreatedAt,
			Relationship: m[model.UserID],
		})
	}
	res.OkWithList(list, count, c)
}

// UnFocusUserView  取消关注用户
func (FocusApi) UnFocusUserView(c *gin.Context) {
	cr := middleware.GetBind[FocusUserRequest](c)
	claims := jwts.GetClaims(c)
	if cr.FocusUserID == claims.UserID {
		res.FailWithMsg("您时刻都在关注自己", c)
		return
	}
	var user models.User
	err := global.DB.Take(&user, cr.FocusUserID).Error
	if err != nil {
		res.FailWithMsg("取关用户不存在", c)
		return
	}
	// 查之前是否已经关注过他
	var focus models.UserFocus
	err = global.DB.Take(&focus, "user_id = ? and focus_user_id = ?", claims.UserID, cr.FocusUserID).Error
	if err != nil {
		res.FailWithMsg("未关注此用户", c)
		return
	}
	// 取消关注
	global.DB.Delete(&focus)
	res.OkWithMsg("取消关注成功", c)
	return
}
