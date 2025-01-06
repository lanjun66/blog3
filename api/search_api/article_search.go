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
	"server/models/enum"
	"server/service/redis_service/redis_article"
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
	topArticleIDList := getAdminTopArticleIDList()
	collectMap := redis_article.GetAllCacheCollect()
	diggMap := redis_article.GetAllCacheDigg()
	lookMap := redis_article.GetAllCacheLook()
	commentMap := redis_article.GetAllCacheComment()
	// 未登录用户，只能查两页
	claims, err := jwts.ParseTokenByGin(c)
	if err != nil && claims == nil {
		if cr.Page > 2 || cr.Limit > 10 {
			res.FailWithMsg("查询更多请登录", c)
			return
		}
	}
	if global.ESClient == nil {
		where := global.DB.Where("")
		if cr.Tag != "" {
			where.Where("tags like ?", fmt.Sprintf("%%%s%%", cr.Tag))
		}
		var articleTopMap = map[uint]bool{}
		for _, u := range topArticleIDList {
			articleTopMap[u] = true
		}
		sortMap = map[int8]string{
			0: "",
			1: "created_at desc",
			2: "comment_count desc",
			3: "digg_count desc",
			4: "collect_count desc",
		}
		sort, _ := sortMap[cr.Type]
		cr.Order = sort
		// 服务降级，用户可能未配置es
		_list, count, _ := common.ListQuery(models.Article{}, common.Options{
			Where:        where,
			PageInfo:     cr.PageInfo,
			Preloads:     []string{"Category", "User"},
			Likes:        []string{"title", "abstract"},
			DefaultOrder: sql.ConvertSliceOrderSql(topArticleIDList),
		})
		var list = make([]ArticleListResponse, 0)
		for _, model := range _list {
			model.Content = ""
			model.DiggCount = model.DiggCount + diggMap[model.ID]
			model.CollectCount = model.CollectCount + collectMap[model.ID]
			model.LookCount = model.LookCount + lookMap[model.ID]
			model.CommentCount = model.CommentCount + commentMap[model.ID]
			item := ArticleListResponse{
				Article:      model,
				AdminTop:     articleTopMap[model.ID],
				UserNickName: model.User.Nickname,
				UserAvatar:   model.User.Avatar,
			}
			if model.Category != nil {
				item.CategoryTitle = &model.Category.Title
			}
			list = append(list, item)
		}
		res.OkWithList(list, count, c)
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
	// 把管理员置顶的文章查出来
	var articleIDList []uint
	var articleTopMap = map[uint]bool{}
	if len(topArticleIDList) > 0 {
		var topArticleIDListAny []interface{}
		for _, u := range topArticleIDList {
			topArticleIDListAny = append(topArticleIDListAny, u)
			articleTopMap[u] = true
			// 管理员置顶，任何查询方式都是如此
			articleIDList = append(articleIDList, u)
		}
		query.Should(elastic.NewTermsQuery("id", topArticleIDListAny...).Boost(10))
	}
	if cr.Type == 0 { //只有猜你喜欢，才会代入用户喜欢标签查询
		claims, err := jwts.ParseTokenByGin(c)
		if err == nil && claims != nil {
			// 查用户感兴趣分类，才会在猜你喜欢查询
			var userConf models.UserConf
			err = global.DB.Take(&userConf, "user_id = ?", claims.UserID).Error
			if err != nil {
				res.FailWithMsg("用户配置不存在", c)
				return
			}
			if len(userConf.LikeTags) > 0 {
				tagQuery := elastic.NewBoolQuery()
				var tagAnyList []interface{}
				for _, tag := range userConf.LikeTags {
					tagAnyList = append(tagAnyList, tag)
				}
				tagQuery.Should(elastic.NewTermsQuery("tags", tagAnyList...))

				query.Must(tagQuery)
			}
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
		source, _ := query.Source()
		byteData, _ := json.Marshal(source)
		logrus.Errorf("查询失败%v \n %s", err, string(byteData))
		res.FailWithMsg("查询失败", c)
		return
	}
	count := result.Hits.TotalHits.Value
	var searchArticleMap = map[uint]ArticleBaseInfo{}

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
		model.Content = ""
		model.DiggCount = model.DiggCount + diggMap[model.ID]
		model.CollectCount = model.CollectCount + collectMap[model.ID]
		model.LookCount = model.LookCount + lookMap[model.ID]
		model.CommentCount = model.CommentCount + commentMap[model.ID]
		item := ArticleListResponse{
			Article:      model,
			AdminTop:     articleTopMap[model.ID],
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

func getAdminTopArticleIDList() (topArticleIDList []uint) {
	var userIDList []uint
	global.DB.Model(models.User{}).Where("role = ?", enum.AdminRole).Select("id").Scan(&userIDList)
	global.DB.Model(models.UserTopArticle{}).Where("user_id in  ?", userIDList).Select("article_id").Scan(&topArticleIDList)
	return
}
