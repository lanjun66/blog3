// flags/flag_es.go
package flags

import (
	"server/models"
	"server/service/es_service"
)

func EsIndex() {
	article := models.Article{}
	es_service.CreateEsIndex(article.Index(), article.Mapping())
}
