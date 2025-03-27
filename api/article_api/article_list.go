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
	"server/service/redis_service/redis_article"
	"server/utils/jwts"
	"server/utils/sql"
)

type ArticleListRequest struct {
	common.PageInfo
	Type       int8               `form:"type" binding:"required,oneof=1 2 3"` // 1.用户查别人的 2.查自己的 3.管理员查询
	UserID     uint               `form:"userID" `
	CategoryID *uint              `form:"categoryID" `
	Status     enum.ArticleStatus `form:"status" `
	CollectID  int                `form:"collectID" `
}

type ArticleListResponse struct {
	models.Article
	UserTop       bool    `json:"userTop"`  // 是否用户置顶
	AdminTop      bool    `json:"adminTop"` // 是否是管理员置顶
	CategoryTitle *string `json:"categoryTitle"`
	UserNickName  string  `json:"userNickName"`
	UserAvatar    string  `json:"userAvatar"`
}

func (ArticleApi) ArticleListView(c *gin.Context) {
	cr := middleware.GetBind[ArticleListRequest](c)
	var topArticleIDList []uint // [1,2,3] => (1,2,3)

	var orderColumnMap = map[string]bool{
		"look_count desc":    true,
		"digg_count desc":    true,
		"comment_count desc": true,
		"collect_count desc": true,
		"look_count asc":     true,
		"digg_count asc":     true,
		"comment_count asc":  true,
		"collect_count asc":  true,
	}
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
		cr.Order = ""
		if cr.CollectID != 0 {
			if cr.UserID == 0 {
				res.FailWithMsg("请传入用户id", c)
				return
			}
			var userConf models.UserConf
			err := global.DB.Take(&userConf, "user_id = ? ", cr.UserID).Error
			if err != nil {
				res.FailWithMsg("用户不存在", c)
				return
			}
			if !userConf.PublicCollect {
				res.FailWithMsg("用户未开启我的收藏", c)
				return
			}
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
	query := global.DB.Where("")
	if cr.CollectID != 0 {
		var articleIDList []uint
		if cr.CollectID != -1 {
			global.DB.Model(models.UserArticleCollect{}).Where("collect_id = ?", cr.CollectID).
				Select("article_id").Scan(&articleIDList)
		} else {
			// 查这个人所有收藏夹id
			if cr.UserID == 0 {
				res.FailWithMsg("查所有收藏文章，需要用户id", c)
				return
			}
			global.DB.Model(models.UserArticleCollect{}).Where("user_id = ?", cr.UserID).
				Select("article_id").Scan(&articleIDList)
		}

		query.Where("id in ?", articleIDList)
	}
	if cr.Order != "" {
		_, ok := orderColumnMap[cr.Order]
		if !ok {
			res.FailWithMsg("不支持的排序方式", c)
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
	var options = common.Options{
		Likes:        []string{"title"},
		PageInfo:     cr.PageInfo,
		DefaultOrder: "created_at desc",
		Where:        query,
		Preloads:     []string{"Category", "User"},
	}
	if len(topArticleIDList) > 0 {
		options.DefaultOrder = fmt.Sprintf("%s,created_at desc", sql.ConvertSliceOrderSql(topArticleIDList))
	}
	_list, count, _ := common.ListQuery(models.Article{
		UserID:     cr.UserID,
		CategoryID: cr.CategoryID,
		Status:     cr.Status,
	}, options)
	var list = make([]ArticleListResponse, 0)
	collectMap := redis_article.GetAllCacheCollect()
	diggMap := redis_article.GetAllCacheDigg()
	lookMap := redis_article.GetAllCacheLook()
	commentMap := redis_article.GetAllCacheComment()
	for _, v := range _list {
		v.Content = ""
		v.DiggCount = v.DiggCount + diggMap[v.ID]
		v.CollectCount = v.CollectCount + collectMap[v.ID]
		v.LookCount = v.LookCount + lookMap[v.ID]
		v.CommentCount = v.CommentCount + commentMap[v.ID]
		data := ArticleListResponse{
			Article:      v,
			UserTop:      userTopMap[v.ID],
			AdminTop:     adminTopMap[v.ID],
			UserNickName: v.User.Nickname,
			UserAvatar:   v.User.Avatar,
		}
		if v.Category != nil {
			data.CategoryTitle = &v.Category.Title
		}
		list = append(list, data)
	}
	res.OkWithList(list, count, c)
}
