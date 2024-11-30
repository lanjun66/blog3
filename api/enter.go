// api/enter.go
package api

import "server/api/site_api"

type Api struct {
	SiteApi site_api.SiteApi
}

var APP = Api{}
