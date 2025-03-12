// api/article_api/article_category.go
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
)

type CategoryCreateRequest struct {
	ID    uint   `json:"id"`
	Title string `json:"title" binding:"required,max=32"`
}

func (ArticleApi) CategoryCreateView(c *gin.Context) {
	cr := middleware.GetBind[CategoryCreateRequest](c)
	claims := jwts.GetClaims(c)
	var model models.Category
	if cr.ID == 0 {
		// 创建
		err := global.DB.Take(&model, "user_id = ? and title = ? ", claims.UserID, cr.Title).Error
		if err == nil {
			res.FailWithMsg("分类名称重复", c)
			return
		}
		err = global.DB.Create(&models.Category{
			Title:  cr.Title,
			UserID: claims.UserID,
		}).Error
		if err != nil {
			res.FailWithMsg("创建分类失败", c)
			return
		}
		res.OkWithMsg("创建分类成功", c)
		return
	}
	// 编辑
	err := global.DB.Take(&model, "user_id = ? and id = ? ", claims.UserID, cr.ID).Error
	if err != nil {
		res.FailWithMsg("分类不存在", c)
		return
	}
	err = global.DB.Model(&model).Update("title", cr.Title).Error
	if err != nil {
		res.FailWithMsg("更新分类失败", c)
		return
	}
	res.OkWithMsg("更新分类成功", c)
	return
}

type CategoryListRequest struct {
	common.PageInfo
	UserID uint `form:"userID"`
	Type   int8 `form:"type" binding:"required,oneof=1 2 3"` // 1 查自己 2 查别人 3 后台
}
type CategoryListResponse struct {
	models.Category
	ArticleCount int    `json:"articleCount"`
	Nickname     string `json:"nickname,omitempty"`
	Avatar       string `json:"avatar,omitempty"`
}

func (ArticleApi) CategoryListView(c *gin.Context) {
	cr := middleware.GetBind[CategoryListRequest](c)
	var preload = []string{"ArticleList"}
	switch cr.Type {
	case 1:
		claims, err := jwts.ParseTokenByGin(c)
		if err != nil {
			res.FailWithMsg("用户不存在", c)
			return
		}
		cr.UserID = claims.UserID
	case 2:
	case 3:
		claims, err := jwts.ParseTokenByGin(c)
		if err != nil {
			res.FailWithMsg("用户不存在", c)
			return
		}
		if claims.Role != enum.AdminRole {
			res.FailWithMsg("权限错误", c)
			return
		}
		preload = append(preload, "User")
	}
	_list, count, _ := common.ListQuery(models.Category{
		UserID: cr.UserID,
	}, common.Options{
		PageInfo: cr.PageInfo,
		Likes:    []string{"title"},
		Preloads: preload,
	})

	var list = make([]CategoryListResponse, 0)
	for _, l := range _list {
		list = append(list, CategoryListResponse{
			Category:     l,
			ArticleCount: len(l.ArticleList),
			Nickname:     l.User.Nickname,
			Avatar:       l.User.Avatar,
		})
	}
	res.OkWithList(list, count, c)
}

func (ArticleApi) CategoryRemoveView(c *gin.Context) {
	var cr = middleware.GetBind[models.RemoveRequest](c)
	var list []models.Category
	query := global.DB.Where("id in ?", cr.IDList)
	claims := jwts.GetClaims(c)
	if claims.Role != enum.AdminRole {
		query.Where("user_id = ?", claims.UserID)
	}
	global.DB.Where(query).Find(&list)

	if len(list) > 0 {
		err := global.DB.Delete(&list).Error
		if err != nil {
			res.FailWithMsg("删除分类失败", c)
			return
		}
	}
	msg := fmt.Sprintf("删除分类成功，共删除%d条", len(list))
	res.OkWithMsg(msg, c)
}

func (ArticleApi) CategoryOptionsView(c *gin.Context) {
	claims := jwts.GetClaims(c)
	var list []models.OptionResponse[uint]
	global.DB.Model(models.Category{}).Where("user_id = ?", claims.UserID).
		Select("id as value", "title as label").Scan(&list)
	res.OkWithData(list, c)
}
