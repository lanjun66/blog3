// api/enter.go
package api

import (
	"server/api/banner_api"
	"server/api/captcha_api"
	"server/api/image_api"
	"server/api/log_api"
	"server/api/site_api"
	"server/api/user_api"
)

type Api struct {
	SiteApi    site_api.SiteApi
	LogApi     log_api.LogApi
	ImageApi   image_api.ImageApi
	BannerApi  banner_api.BannerApi
	CaptchaApi captcha_api.CaptchaApi
	UserApi    user_api.UserApi
}

var APP = Api{}
