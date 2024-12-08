// api/enter.go
package api

import (
	"server/api/log_api"
	"server/api/site_api"
)

type Api struct {
	SiteApi site_api.SiteApi
	LogApi  log_api.LogApi
}

var APP = Api{}
