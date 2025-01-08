// api/ai_api/article_ai.go
package ai_api

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/olivere/elastic/v7"
	"github.com/sirupsen/logrus"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/service/ai_service"
	"strings"
)

type ArticleAiRequest struct {
	Content string `json:"content" binding:"required"`
}

func (AiApi) ArticleAiView(c *gin.Context) {
	cr := middleware.GetBind[ArticleAiRequest](c)
	if !global.Config.Ai.Enable {
		res.FailWithMsg("站点未启用ai功能", c)
		return
	}
	query := elastic.NewBoolQuery()
	query.Should(
		elastic.NewMatchQuery("title", cr.Content),
		elastic.NewMatchQuery("abstract", cr.Content),
		elastic.NewMatchQuery("content", cr.Content),
	)
	// 只能查发布的文章
	query.Must(elastic.NewTermQuery("status", 3))
	result, err := global.ESClient.
		Search(models.Article{}.Index()).
		Query(query).
		From(1).
		Size(10).
		Do(context.Background())
	if err != nil {
		source, _ := query.Source()
		byteData, _ := json.Marshal(source)
		logrus.Errorf("查询失败%v \n %s", err, string(byteData))
		res.FailWithMsg("查询失败", c)
		return
	}
	var list []string
	for _, hit := range result.Hits.Hits {
		list = append(list, string(hit.Source))
	}
	content := "[" + strings.Join(list, ",") + "]"
	msgChan, err := ai_service.ChatStream(cr.Content, content)
	if err != nil {
		res.FailWithMsg("ai分析失败", c)
		return
	}
	for s := range msgChan {
		fmt.Printf(s)
	}
	res.OkWithData(list, c)
}
