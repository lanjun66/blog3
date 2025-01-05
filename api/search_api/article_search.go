// api/search_api/article_search.go
package search_api

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/olivere/elastic/v7"
	"github.com/sirupsen/logrus"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/utils/jwts"
	"server/utils/sql"
)

type ArticleSearchRequest struct {
	common.PageInfo
	Tag  string `form:"tag"`
	Type int8   `form:"type"` // 0猜你喜欢 1 最新发布 2 最多回复 3 最多点赞 4 最多收藏
}

type ArticleListResponse struct {
	models.Article
	AdminTop      bool    `json:"adminTop"` // 是否是管理员置顶
	CategoryTitle *string `json:"categoryTitle"`
	UserNickName  string  `json:"userNickName"`
	UserAvatar    string  `json:"userAvatar"`
}

type ArticleBaseInfo struct {
	ID       uint   `json:"id"`
	Title    string `json:"title"`
	Abstract string `json:"abstract"`
}

func (SearchApi) ArticleSearchView(c *gin.Context) {
	cr := middleware.GetBind[ArticleSearchRequest](c)
	var sortMap = map[int8]string{
		0: "_score",
		1: "created_at",
		2: "comment_count",
		3: "digg_count",
		4: "collect_count",
	}
	sortKey := sortMap[cr.Type]
	if sortKey == "" {
		res.FailWithMsg("搜索类型错误", c)
		return
	}
	query := elastic.NewBoolQuery()
	if cr.Key != "" {
		query.Should(
			elastic.NewMatchQuery("title", cr.Key),
			elastic.NewMatchQuery("abstract", cr.Key),
			elastic.NewMatchQuery("content", cr.Key),
		)
	}
	if cr.Tag != "" {
		query.Must(
			elastic.NewTermQuery("tags", cr.Tag),
		)
	}
	// 只能查发布的文章
	query.Must(elastic.NewTermQuery("status", 3))
	claims, err := jwts.ParseTokenByGin(c)
	if err == nil && claims != nil {
		// 查用户感兴趣分类
		var userConf models.UserConf
		err = global.DB.Take(&userConf, "user_id = ?", claims.UserID).Error
		if err != nil {
			res.FailWithMsg("用户配置不存在", c)
			return
		}
		if len(userConf.LikeTags) > 0 {
			tagQuery := elastic.NewBoolQuery()
			for _, tag := range userConf.LikeTags {
				tagQuery.Should(elastic.NewMatchQuery("tags", tag))
			}
			query.Must(tagQuery)
		}
	}
	highlight := elastic.NewHighlight()
	highlight.Field("title")
	highlight.Field("abstract")

	result, err := global.ESClient.
		Search(models.Article{}.Index()).
		Query(query).
		Highlight(highlight).
		From(cr.GetOffset()).
		Size(cr.GetLimit()).
		Sort(sortKey, false).
		Do(context.Background())
	if err != nil {
		fmt.Println(err)
		return
	}
	count := result.Hits.TotalHits.Value
	var searchArticleMap = map[uint]ArticleBaseInfo{}
	var articleIDList []uint
	for _, hit := range result.Hits.Hits {
		fmt.Println(string(hit.Source))
		var art ArticleBaseInfo
		err = json.Unmarshal(hit.Source, &art)
		if err != nil {
			logrus.Warnf("解析失败%s %s", err, string(hit.Source))
			continue
		}
		if len(hit.Highlight["title"]) > 0 {
			art.Title = hit.Highlight["title"][0]
		}
		if len(hit.Highlight["abstract"]) > 0 {
			art.Abstract = hit.Highlight["abstract"][0]
		}
		searchArticleMap[art.ID] = art
		articleIDList = append(articleIDList, art.ID)
	}
	where := global.DB.Where("id in ?", articleIDList)
	_list, _, _ := common.ListQuery(models.Article{}, common.Options{
		Where:        where,
		Preloads:     []string{"Category", "User"},
		DefaultOrder: sql.ConvertSliceOrderSql(articleIDList),
	})
	var list = make([]ArticleListResponse, 0)
	for _, model := range _list {
		item := ArticleListResponse{
			Article:      model,
			AdminTop:     true,
			UserNickName: model.User.Nickname,
			UserAvatar:   model.User.Avatar,
		}
		if model.Category != nil {
			item.CategoryTitle = &model.Category.Title
		}
		item.Title = searchArticleMap[model.ID].Title
		item.Abstract = searchArticleMap[model.ID].Abstract
		list = append(list, item)
	}
	res.OkWithList(list, int(count), c)
}
