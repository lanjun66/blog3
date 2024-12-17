// api/user_api/user_base_info.go
package user_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/models"
)

type UserBaseInfoResponse struct {
	UserID       uint   `json:"userID"`
	Nickname     string `json:"nickname"`
	CodeAge      int    `json:"codeAge"`
	Avatar       string `json:"avatar"`
	LookCount    int    `json:"lookCount"`
	ArticleCount int    `json:"articleCount"`
	FansCount    int    `json:"fansCount"`
	FollowCount  int    `json:"followCount"`
	Place        string `json:"place"` // ip 归属地
}

func (UserApi) UserBaseInfoView(c *gin.Context) {
	var cr models.IDRequest
	err := c.ShouldBindQuery(&cr)
	if err != nil {
		res.FailWithError(err, c)
		return
	}
	var user models.User
	err = global.DB.Take(&user, cr.ID).Error
	if err != nil {
		res.FailWithMsg("不存在的用户", c)
		return
	}

	data := UserBaseInfoResponse{
		UserID:       user.ID,
		Nickname:     user.Nickname,
		CodeAge:      user.CodeAge(),
		Avatar:       user.Avatar,
		LookCount:    1,
		ArticleCount: 1, // Todo: 把文章做完
		FansCount:    1, // Todo: 把好友关系做完
		FollowCount:  1,
		Place:        user.Addr,
	}
	res.OkWithData(data, c)
}
