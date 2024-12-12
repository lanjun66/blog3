// api/enter.go
package api

import (
	"server/api/image_api"
	"server/api/log_api"
	"server/api/site_api"
)

type Api struct {
	SiteApi  site_api.SiteApi
	LogApi   log_api.LogApi
	ImageApi image_api.ImageApi
}

var APP = Api{}
