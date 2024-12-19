// api/user_api/user_info_update.go
package user_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/models"
	"server/models/enum"
	"server/utils/jwts"
	"server/utils/mps"
	"time"
)

type UserInfoUpdateRequest struct {
	Username           *string    `json:"username" s-u:"username"`
	Nickname           *string    `json:"nickname" s-u:"nickname"`
	Abstract           *string    `json:"abstract" s-u:"abstract"`
	Avatar             *string    `json:"avatar" s-u:"avatar"` // 头像
	LikeTags           *[]string  `json:"likeTags" s-u-c:"like_tags"`
	UpdateUsernameDate *time.Time `json:"updateUsernameDate" s-u-c:"update_username_date"` // 上次用户名修改时间
	PublicCollect      *bool      `json:"publicCollect" s-u-c:"public_collect"`            // 公开收藏
	PublicFollow       *bool      `json:"publicFollow" s-u-c:"public_follow"`              // 公开关注
	PublicFans         *bool      `json:"publicFans" s-u-c:"public_fans"`                  // 公开我的粉丝
	HomeStyleID        *uint      `json:"homeStyleID" s-u-c:"home_style_id"`               // 主页样式id

}

func (UserApi) UserInfoUpdateView(c *gin.Context) {
	var cr UserInfoUpdateRequest
	if err := c.ShouldBind(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	userMap := mps.StructToMap(cr, "s-u")
	userConfMap := mps.StructToMap(cr, "s-u-c")
	fmt.Println("userMap", userMap)
	fmt.Println("userMapConf", userConfMap)

	claims := jwts.GetClaims(c)
	if len(userMap) > 0 {
		var user models.User
		err := global.DB.Preload("UserConf").Take(&user, claims.UserID).Error
		if err != nil {
			res.FailWithMsg("用户不存在", c)
			return
		}
		// 判断
		if cr.Username != nil {
			var userCount int64
			global.DB.Model(&models.User{}).
				Where("username = ? and id <> ?", *cr.Username, claims.UserID).
				Count(&userCount)
			if userCount > 0 {
				res.FailWithMsg("用户名已被使用", c)
				return
			}
			var uud = user.UserConf.UpdateUsernameDate
			if uud != nil {
				if time.Now().Sub(*uud).Hours() < 720 {
					res.FailWithMsg("用户名30天内只能修改一次", c)
					return
				}
			}
			userConfMap["update_username_date"] = time.Now()

		}

		if cr.Avatar != nil || cr.Nickname != nil {
			if user.RegisterSource == enum.RegisterQQSourceType {
				res.FailWithMsg("QQ注册用户不能修改昵称与头像", c)
				return
			}
		}
		err = global.DB.Model(&user).Updates(userMap).Error
		if err != nil {
			res.FailWithMsg("用户信息修改失败", c)
			return
		}
	}
	if len(userConfMap) > 0 {
		var userConf models.UserConf
		err := global.DB.Take(&userConf, "user_id = ? ", claims.UserID).Error
		if err != nil {
			res.FailWithMsg("用户配置信息不存在", c)
			return
		}
		err = global.DB.Model(&userConf).Updates(userConfMap).Error
		if err != nil {
			res.FailWithMsg("用户信息配置修改失败", c)
			return
		}
	}
	res.OkWithMsg("用户信息修改成功", c)
}
