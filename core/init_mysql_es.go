// core/init_mysql_es.go
package core

import (
	"github.com/sirupsen/logrus"
	"server/global"
	river "server/service/river_service"
)

func InitMysqlES() {
	if !global.Config.River.Enable {
		logrus.Infof("关闭mysql同步操作")
		return
	}
	r, err := river.NewRiver()
	if err != nil {
		logrus.Fatal(err)
	}
	go r.Run()
}
