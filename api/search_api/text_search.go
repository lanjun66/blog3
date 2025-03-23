// api/search_api/text_search.go
package search_api

import (
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/olivere/elastic/v7"
	"github.com/sirupsen/logrus"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/service/text_service"
)

type TextSearchRequest struct {
	common.PageInfo
}

type TextSearchResponse struct {
	ArticleID uint   `json:"articleID"`
	Head      string `json:"head"`
	Body      string `json:"body"`
	Flag      string `json:"flag"`
}

func (SearchApi) TextSearchView(c *gin.Context) {
	cr := middleware.GetBind[TextSearchRequest](c)

	if global.ESClient == nil { // 服务降级，用户可能未配置es
		_list, count, _ := common.ListQuery(models.TextModel{}, common.Options{
			Preloads: []string{"Category", "User"},
			Likes:    []string{"head", "body"},
		})
		var list = make([]TextSearchResponse, 0)
		for _, model := range _list {
			list = append(list, TextSearchResponse{
				ArticleID: model.ArticleID,
				Head:      model.Head,
				Body:      model.Body,
				Flag:      model.Head,
			})
		}
		res.OkWithList(list, count, c)
		return
	}
	query := elastic.NewBoolQuery()
	if cr.Key != "" {
		query.Should(
			elastic.NewMatchQuery("head", cr.Key),
			elastic.NewMatchQuery("body", cr.Key),
		)
	}

	highlight := elastic.NewHighlight()
	highlight.Field("head")
	highlight.Field("body")

	result, err := global.ESClient.
		Search(models.TextModel{}.Index()).
		Query(query).
		Highlight(highlight).
		From(cr.GetOffset()).
		Size(cr.GetLimit()).
		Do(context.Background())
	if err != nil {
		source, _ := query.Source()
		byteData, _ := json.Marshal(source)
		logrus.Errorf("查询失败%v \n %s", err, string(byteData))
		res.FailWithMsg("查询失败", c)
		return
	}
	count := result.Hits.TotalHits.Value
	var list = make([]TextSearchResponse, 0)
	for _, hit := range result.Hits.Hits {
		var item text_service.TextModel
		err = json.Unmarshal(hit.Source, &item)
		if err != nil {
			logrus.Warnf("解析失败%s %s", err, string(hit.Source))
			continue
		}
		head := item.Head
		if len(hit.Highlight["head"]) > 0 {
			item.Head = hit.Highlight["head"][0]
		}
		if len(hit.Highlight["body"]) > 0 {
			item.Body = hit.Highlight["body"][0]
		}
		list = append(list, TextSearchResponse{
			ArticleID: item.ArticleID,
			Head:      item.Head,
			Body:      item.Body,
			Flag:      head,
		})
	}
	res.OkWithList(list, int(count), c)
}
