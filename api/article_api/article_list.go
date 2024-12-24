// api/article_api/article_list.go
package article_api

import (
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/utils/jwts"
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
	_list, count, _ := common.ListQuery(models.Article{
		UserID:     cr.UserID,
		CategoryID: cr.CategoryID,
		Status:     cr.Status,
	}, common.Options{
		Likes:    []string{"title"},
		PageInfo: cr.PageInfo,
	})

	var list = make([]ArticleListResponse, 0)
	for _, v := range _list {
		v.Content = ""
		list = append(list, ArticleListResponse{
			Article: v,
		})
	}
	res.OkWithList(list, count, c)
}
