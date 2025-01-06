// flags/flag_es.go
package flags

import (
	"github.com/sirupsen/logrus"
	"server/global"
	"server/models"
	"server/service/es_service"
)

func EsIndex() {
	if global.ESClient == nil {
		logrus.Warnf("未开启es连接")
		return
	}
	article := models.Article{}
	es_service.CreateEsIndex(article.Index(), article.Mapping())
	text := models.TextModel{}
	es_service.CreateEsIndex(text.Index(), text.Mapping())
}
