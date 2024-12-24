// api/article_api/article_list.go
package article_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/utils/jwts"
	"server/utils/sql"
)

type ArticleListRequest struct {
	common.PageInfo
	Type       int8               `form:"type" binding:"required,oneof=1 2 3"` // 1.用户查别人的 2.查自己的 3.管理员查询
	UserID     uint               `form:"userID" `
	CategoryID *uint              `form:"categoryID" `
	Status     enum.ArticleStatus `form:"status" `
}

type ArticleListResponse struct {
	models.Article
	UserTop  bool `json:"userTop"`  // 是否用户置顶
	AdminTop bool `json:"adminTop"` // 是否是管理员置顶
}

func (ArticleApi) ArticleListView(c *gin.Context) {
	cr := middleware.GetBind[ArticleListRequest](c)
	var topArticleIDList []uint // [1,2,3] => (1,2,3)
	switch cr.Type {
	case 1: // 查别人，用户id必须填
		if cr.UserID == 0 {
			res.FailWithMsg("用户id必填", c)
			return
		}
		if cr.Page > 2 || cr.Limit > 10 {
			res.FailWithMsg("查询更多请登录", c)
			return
		}
		cr.Status = 0
	case 2: // 自己查自己
		claims, err := jwts.ParseTokenByGin(c)
		if err != nil {
			res.FailWithMsg("请登录", c)
			return
		}
		cr.UserID = claims.UserID
	case 3: //管理员
		claims, err := jwts.ParseTokenByGin(c)
		if !(err == nil && claims.Role == enum.AdminRole) {
			res.FailWithMsg("角色错误", c)
			return
		}
	}
	var userTopMap = map[uint]bool{}
	var adminTopMap = map[uint]bool{}
	if cr.UserID != 0 {
		var userTopArticleList []models.UserTopArticle
		global.DB.Preload("User").Order("created_at desc").
			Find(&userTopArticleList, "user_id = ? ", cr.UserID)
		for _, ut := range userTopArticleList {
			topArticleIDList = append(topArticleIDList, ut.ArticleID)
			if ut.User.Role == enum.AdminRole {
				adminTopMap[ut.ArticleID] = true
			}
			userTopMap[ut.ArticleID] = true
		}
	}
	_list, count, _ := common.ListQuery(models.Article{
		UserID:     cr.UserID,
		CategoryID: cr.CategoryID,
		Status:     cr.Status,
	}, common.Options{
		Likes:        []string{"title"},
		PageInfo:     cr.PageInfo,
		DefaultOrder: fmt.Sprintf("%s,created_at desc", sql.ConvertSliceOrderSql(topArticleIDList)),
	})
	fmt.Printf("%s\n", sql.ConvertSliceOrderSql(topArticleIDList))
	var list = make([]ArticleListResponse, 0)
	for _, v := range _list {
		v.Content = ""
		list = append(list, ArticleListResponse{
			Article:  v,
			UserTop:  userTopMap[v.ID],
			AdminTop: adminTopMap[v.ID],
		})
	}
	res.OkWithList(list, count, c)
}
