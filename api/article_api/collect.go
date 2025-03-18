// api/article_api/collect.go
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

type CollectCreateRequest struct {
	ID       uint   `json:"id"`
	Title    string `json:"title" binding:"required,max=32"`
	Abstract string `json:"abstract"`
	Cover    string `json:"cover"`
}

func (ArticleApi) CollectCreateView(c *gin.Context) {
	cr := middleware.GetBind[CollectCreateRequest](c)
	claims := jwts.GetClaims(c)
	var model models.Collect
	if cr.ID == 0 {
		// 创建
		err := global.DB.Take(&model, "id = ? and title = ? ", claims.UserID, cr.Title).Error
		if err == nil {
			res.FailWithMsg("收藏夹名称重复", c)
			return
		}
		err = global.DB.Create(&models.Collect{
			Title:    cr.Title,
			UserID:   claims.UserID,
			Abstract: cr.Abstract,
			Cover:    cr.Cover,
		}).Error
		if err != nil {
			res.FailWithMsg("创建收藏夹失败", c)
			return
		}
		res.OkWithMsg("创建收藏夹成功", c)
		return
	}
	// 编辑
	err := global.DB.Take(&model, "user_id = ? and id = ? ", claims.UserID, cr.ID).Error
	if err != nil {
		res.FailWithMsg("收藏夹不存在", c)
		return
	}
	err = global.DB.Model(&model).Updates(map[string]any{
		"title":    cr.Title,
		"abstract": cr.Abstract,
		"cover":    cr.Cover,
	}).Error
	if err != nil {
		res.FailWithMsg("更新收藏夹失败", c)
		return
	}
	res.OkWithMsg("更新收藏夹成功", c)
	return
}

type CollectListRequest struct {
	common.PageInfo
	UserID    uint `form:"userID"`
	Type      int8 `form:"type" binding:"required,oneof=1 2 3"` // 1 查自己 2 查别人 3 后台
	ArticleID uint `form:"articleID"`
}
type CollectListResponse struct {
	models.Collect
	ArticleCount int    `json:"articleCount"`
	Nickname     string `json:"nickname,omitempty"`
	Avatar       string `json:"avatar,omitempty"`
	ArticleUse   bool   `json:"articleUse,omitempty"`
}

func (ArticleApi) CollectListView(c *gin.Context) {
	cr := middleware.GetBind[CollectListRequest](c)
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
	_list, count, _ := common.ListQuery(models.Collect{
		UserID: cr.UserID,
	}, common.Options{
		PageInfo: cr.PageInfo,
		Likes:    []string{"title"},
		Preloads: preload,
	})

	var list = make([]CollectListResponse, 0)
	for _, l := range _list {
		item := CollectListResponse{
			Collect:      l,
			ArticleCount: len(l.ArticleList),
			Nickname:     l.User.Nickname,
			Avatar:       l.User.Avatar,
		}
		for _, model := range l.ArticleList {
			if model.ArticleID == cr.ArticleID {
				item.ArticleUse = true
				break
			}
		}
		list = append(list, item)
	}
	res.OkWithList(list, count, c)
}

func (ArticleApi) CollectRemoveView(c *gin.Context) {
	var cr = middleware.GetBind[models.RemoveRequest](c)
	var list []models.Collect
	query := global.DB.Where("id in ?", cr.IDList)
	claims := jwts.GetClaims(c)
	if claims.Role != enum.AdminRole {
		query.Where("user_id = ?", claims.UserID)
	}
	global.DB.Where(query).Find(&list)

	if len(list) > 0 {
		err := global.DB.Delete(&list).Error
		if err != nil {
			res.FailWithMsg("删除收藏夹失败", c)
			return
		}
	}
	msg := fmt.Sprintf("删除收藏夹成功，共删除%d条", len(list))
	res.OkWithMsg(msg, c)
}
