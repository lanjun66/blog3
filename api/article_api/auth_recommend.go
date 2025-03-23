// api/article_api/auth_recommend.go
package article_api

import (
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum/relationship_enum"
	"server/service/focus_service"
	"server/utils/jwts"
)

type AuthRecommendResponse struct {
	UserID       uint   `json:"userID"`
	UserNickname string `json:"userNickname"`
	UserAvatar   string `json:"userAvatar"`
	UserAbstract string `json:"userAbstract"`
}

func (ArticleApi) AuthRecommendView(c *gin.Context) {
	cr := middleware.GetBind[common.PageInfo](c)
	var count int
	var userIDList []uint
	global.DB.Model(models.Article{}).Group("user_id").Select("count(*)").Scan(&count)
	global.DB.Model(models.Article{}).Group("user_id").
		Offset(cr.GetOffset()).
		Limit(cr.GetLimit()).
		Select("user_id").Scan(&userIDList)

	claims, err := jwts.ParseTokenByGin(c)
	if err == nil && claims != nil {
		m := focus_service.CalUserPatchRelationShip(claims.UserID, userIDList)
		userIDList = []uint{}
		for u, relationship := range m {
			if relationship == relationship_enum.RelationStranger || relationship == relationship_enum.RelationFans {
				userIDList = append(userIDList, u)
			}
		}
	}
	var userList []models.User
	global.DB.Find(&userList, "id in ?", userIDList)
	var list = make([]AuthRecommendResponse, 0)
	for _, model := range userList {
		list = append(list, AuthRecommendResponse{
			UserID:       model.ID,
			UserNickname: model.Nickname,
			UserAvatar:   model.Avatar,
			UserAbstract: model.Abstract,
		})
	}
	res.OkWithList(list, count, c)
}
