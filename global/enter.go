package global

import (
	"github.com/go-redis/redis"
	"gorm.io/gorm"
	"server/conf"
)

var (
	Config *conf.Config
	DB     *gorm.DB
	Redis  *redis.Client
)

const (
	VERSION = "3.0.1"
)
