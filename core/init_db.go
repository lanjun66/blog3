package core

import (
	"github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/plugin/dbresolver"
	"server/global"
	"time"
)

func InitDB() *gorm.DB {
	if len(global.Config.DB) == 0 {
		logrus.Fatalf("未配置数据库")
	}
	dc := global.Config.DB[0] // 读库
	// Todo: pgsql的支持
	//连接MYSQL, 获得DB类型实例，用于后面的数据库读写操作。
	db, err := gorm.Open(mysql.Open(dc.DSN()), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true, // 不生成外键约束
	})
	if err != nil {
		logrus.Fatalf(" 数据库连接失败%s", err)
	}
	sqlDB, err := db.DB()
	sqlDB.SetMaxIdleConns(10)           // 设置连接池中的最大空闲连接数，避免频繁创建和销毁连接。
	sqlDB.SetMaxOpenConns(100)          // 设置最大打开连接数，用于限制数据库服务器的压力。
	sqlDB.SetConnMaxLifetime(time.Hour) // 设置连接的最长存活时间。
	// 连接成功
	logrus.Infof("数据库连接成功")
	if len(global.Config.DB) > 1 {
		// 读写库不为空，注册读写分离配置
		var readList []gorm.Dialector
		for _, d := range global.Config.DB[1:] {
			readList = append(readList, mysql.Open(d.DSN()))
		}
		err = db.Use(dbresolver.Register(dbresolver.Config{
			Sources:  []gorm.Dialector{mysql.Open(dc.DSN())}, // 写
			Replicas: readList,                               // 读
			Policy:   dbresolver.RandomPolicy{},
		}))
		if err != nil {
			logrus.Fatalf("读写配置错误 %s", err)
		}

	}

	return db

}
