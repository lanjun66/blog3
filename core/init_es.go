// core/init_es.go
package core

import (
	"github.com/olivere/elastic/v7"
	"github.com/sirupsen/logrus"
	"server/global"
)

func EsConnect() *elastic.Client {
	es := global.Config.ES
	if !es.Enable || es.Addr == "" {
		return nil
	}
	client, err := elastic.NewClient(
		elastic.SetURL(es.Url()),
		elastic.SetSniff(false),
		elastic.SetBasicAuth(es.Username, es.Password),
	)
	if err != nil {
		logrus.Panicf("es链接失败%v", err)
		return nil
	}
	logrus.Infof("es链接成功")
	return client
}
