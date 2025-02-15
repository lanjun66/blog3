// service/cron_service/sync_flow_flow.go
package cron_service

import (
	"server/global"
	"server/models"
	"server/service/redis_service/redis_site"
)

// SyncSiteFlow 同步网站访问量
func SyncSiteFlow() {
	flow := redis_site.GetFlow()
	global.DB.Create(&models.SiteFlow{Count: flow})
	redis_site.ClearFlow()
}
