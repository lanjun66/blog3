// api/user_api/user_detail.go
package user_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/models"
	"server/models/enum"
	"server/utils/jwts"
	"time"
)

type UserDetailResponse struct {
	ID             uint `json:"id"`
	CreatedAt      time.Time
	Username       string                  `json:"username"`
	Nickname       string                  `json:"nickname"`
	Abstract       string                  `json:"abstract"`
	Avatar         string                  `json:"avatar"`
	RegisterSource enum.RegisterSourceType `json:"registerSource"`
	CodeAge        int                     `json:"codeAge"`
	Role           enum.RoleType           `json:"role"`
	Email          string                  `json:"email"`
	UsePassword    bool                    `json:"usePassword"`
	models.UserConf
}

func (UserApi) UserDetailView(c *gin.Context) {
	claims := jwts.GetClaims(c)
	//fmt.Println("claims:", claims)
	var user models.User
	err := global.DB.Preload("UserConf").Take(&user, claims.UserID).Error
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}

	var data = UserDetailResponse{
		ID:             user.ID,
		CreatedAt:      user.CreatedAt,
		Username:       user.Username,
		Nickname:       user.Nickname,
		Abstract:       user.Abstract,
		Avatar:         user.Avatar,
		RegisterSource: user.RegisterSource,
		CodeAge:        user.CodeAge(),
		Role:           user.Role,
		Email:          user.Email,
	}
	if user.Password != "" {
		data.UsePassword = true
	}
	if user.UserConf != nil {
		data.UserConf = *user.UserConf
	}
	res.OkWithData(data, c)

}
