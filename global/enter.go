package global

import (
	"gorm.io/gorm"
	"server/conf"
)

var (
	Config *conf.Config
	DB     *gorm.DB
)
