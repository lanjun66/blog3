package global

import (
	"github.com/go-redis/redis"
	"github.com/mojocn/base64Captcha"
	"gorm.io/gorm"
	"server/conf"
)

var (
	Config       *conf.Config
	DB           *gorm.DB
	Redis        *redis.Client
	CaptchaStore = base64Captcha.DefaultMemStore
)

const (
	VERSION = "3.0.1"
)
