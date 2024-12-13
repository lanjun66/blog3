// api/enter.go
package api

import (
	"server/api/banner_api"
	"server/api/image_api"
	"server/api/log_api"
	"server/api/site_api"
)

type Api struct {
	SiteApi   site_api.SiteApi
	LogApi    log_api.LogApi
	ImageApi  image_api.ImageApi
	BannerApi banner_api.BannerApi
}

var APP = Api{}
