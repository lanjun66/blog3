// api/user_api/user_base_info.go
package user_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/models"
	"server/models/enum/relationship_enum"
	"server/service/focus_service"
	"server/service/redis_service/redis_user"
	"server/utils/jwts"
)

type UserBaseInfoResponse struct {
	UserID        uint                           `json:"userID"`
	Nickname      string                         `json:"nickname"`
	CodeAge       int                            `json:"codeAge"`
	Avatar        string                         `json:"avatar"`
	LookCount     int                            `json:"lookCount"`
	ArticleCount  int                            `json:"articleCount"`
	FansCount     int                            `json:"fansCount"`
	FollowCount   int                            `json:"followCount"`
	Place         string                         `json:"place"`         // ip 归属地
	PublicCollect bool                           `json:"publicCollect"` // 公开收藏
	PublicFollow  bool                           `json:"publicFollow"`  // 公开关注
	PublicFans    bool                           `json:"publicFans"`    // 公开我的粉丝
	HomeStyleID   uint                           `json:"homeStyleID"`   // 主页样式id
	Relationship  relationship_enum.Relationship `json:"relationship"`
}

func (UserApi) UserBaseInfoView(c *gin.Context) {
	var cr models.IDRequest
	err := c.ShouldBindQuery(&cr)
	if err != nil {
		res.FailWithError(err, c)
		return
	}
	var user models.User
	err = global.DB.Preload("UserConf").Preload("ArticleList").Take(&user, cr.ID).Error
	if err != nil {
		res.FailWithMsg("不存在的用户", c)
		return
	}
	data := UserBaseInfoResponse{
		UserID:        user.ID,
		Nickname:      user.Nickname,
		CodeAge:       user.CodeAge(),
		Avatar:        user.Avatar,
		LookCount:     user.UserConf.LookCount + redis_user.GetCacheLook(cr.ID),
		ArticleCount:  len(user.ArticleList),
		FansCount:     0,
		FollowCount:   0,
		Place:         user.Addr,
		PublicCollect: user.UserConf.PublicCollect,
		PublicFollow:  user.UserConf.PublicFollow,
		PublicFans:    user.UserConf.PublicFans,
		HomeStyleID:   user.UserConf.HomeStyleID,
	}
	claims, err := jwts.ParseTokenByGin(c)
	if err == nil && claims != nil {
		data.Relationship = focus_service.CalUserRelationShip(claims.UserID, cr.ID)
	}
	var focusList []models.UserFocus
	global.DB.Find(&focusList, "user_id = ? or focus_user_id = ?", cr.ID, cr.ID)
	for _, model := range focusList {
		if model.UserID == cr.ID {
			data.FansCount++
		}
		if model.FocusUserID == cr.ID {
			data.FollowCount++
		}
	}
	redis_user.SetCacheLook(cr.ID, true)

	res.OkWithData(data, c)
}
