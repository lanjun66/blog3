// api/article_api/article_look.go
package article_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/models/enum"
	"server/service/redis_service/redis_article"
	"server/utils/jwts"
	"time"
)

type ArticleLookRequest struct {
	ArticleID  uint `json:"articleID" binding:"required"`
	TimeSecond int  `json:"timeSecond"`
}

func (ArticleApi) ArticleLookView(c *gin.Context) {
	cr := middleware.GetBind[ArticleLookRequest](c)
	var article models.Article
	err := global.DB.Take(&article, "status = ? and id = ?", enum.ArticlePublished, cr.ArticleID).Error
	if err != nil {
		res.FailWithMsg("文章不存在", c)
		return
	}
	// TODO: 未登录用户，浏览量如何加
	claims, err := jwts.ParseTokenByGin(c)
	if err != nil {
		res.OkWithMsg("未登录", c)
		return
	}
	// 引入缓存
	// 当天这个用户请求这个文章，将用户id和文章id作为key存入缓存；
	// 进行判断，存在直接返回
	if redis_article.GetUserArticleHistoryCache(cr.ArticleID, claims.UserID) {
		logrus.Infof("在缓存里面")
		res.OkWithMsg("成功", c)
		return
	}
	// 查这个文章有没有在足迹
	var history models.UserArticleWatchHistory
	err = global.DB.Take(&history, "article_id = ? and user_id = ? and create_at > ? and create_at < ?",
		cr.ArticleID, claims.UserID,
		time.Now().Format("2006-01-02")+"00:00:00",
		time.Now().Format("2006-01-02 15:04:05"),
	).Error
	if err == nil {
		res.OkWithMsg("成功", c)
		return
	}
	err = global.DB.Create(&models.UserArticleWatchHistory{
		ArticleID: cr.ArticleID,
		UserID:    claims.UserID,
	}).Error
	if err != nil {
		res.FailWithMsg("失败", c)
		return
	}
	redis_article.SetCacheLook(cr.ArticleID, true)
	redis_article.SetUserArticleHistoryCache(cr.ArticleID, claims.UserID)
	res.OkWithMsg("成功", c)
}

type ArticleLookListRequest struct {
	common.PageInfo
	UserID uint `form:"userID"`
	Type   uint `form:"type" binding:"required,oneof=1 2"`
}

type ArticleLookListResponse struct {
	ID        uint      `json:"id"`       // 浏览记录id
	LookData  time.Time `json:"lookData"` // 浏览时间
	Title     string    `json:"title"`
	Cover     string    `json:"cover"`
	Nickname  string    `json:"nickname"`
	Avatar    string    `json:"avatar"`
	UserID    uint      `json:"userID"`
	ArticleID uint      `json:"articleID"`
}

func (ArticleApi) ArticleLookListView(c *gin.Context) {
	cr := middleware.GetBind[ArticleLookListRequest](c)
	claims := jwts.GetClaims(c)
	switch cr.Type {
	case 1:
		cr.UserID = claims.UserID
	}
	_list, count, _ := common.ListQuery(models.UserArticleWatchHistory{
		UserID: cr.UserID,
	}, common.Options{
		PageInfo: cr.PageInfo,
		Preloads: []string{"User", "Article"},
	})
	var list = make([]ArticleLookListResponse, 0)
	for _, model := range _list {
		list = append(list, ArticleLookListResponse{
			ID:        model.ID,
			LookData:  model.CreatedAt,
			Title:     model.Article.Title,
			Cover:     model.Article.Cover,
			Nickname:  model.User.Nickname,
			Avatar:    model.User.Avatar,
			UserID:    model.User.ID,
			ArticleID: model.ArticleID,
		})
	}
	res.OkWithList(list, count, c)
}

func (ArticleApi) ArticleRemoveView(c *gin.Context) {
	cr := middleware.GetBind[models.RemoveRequest](c)
	claims := jwts.GetClaims(c)
	var list []models.UserArticleWatchHistory
	global.DB.Find(&list, "user_id = ? and id in ?", claims.UserID, cr.IDList)
	if len(list) > 0 {
		err := global.DB.Delete(&list).Error
		if err != nil {
			res.FailWithMsg("足迹删除失败", c)
			return
		}
	}
	res.OkWithMsg(fmt.Sprintf("删除足迹成功，共删除%d条", len(list)), c)
}
