// api/enter.go
package api

import (
	"server/api/ai_api"
	"server/api/article_api"
	"server/api/banner_api"
	"server/api/captcha_api"
	"server/api/chat_api"
	"server/api/comment_api"
	"server/api/data_api"
	"server/api/focus_api"
	"server/api/global_notification_api"
	"server/api/image_api"
	"server/api/log_api"
	"server/api/search_api"
	"server/api/site_api"
	"server/api/site_msg_api"
	"server/api/user_api"
)

type Api struct {
	SiteApi               site_api.SiteApi
	LogApi                log_api.LogApi
	ImageApi              image_api.ImageApi
	BannerApi             banner_api.BannerApi
	CaptchaApi            captcha_api.CaptchaApi
	UserApi               user_api.UserApi
	ArticleApi            article_api.ArticleApi
	CommentApi            comment_api.CommentApi
	SiteMsgApi            site_msg_api.SiteMsgApi
	GlobalNotificationApi global_notification_api.GlobalNotificationApi
	FocusApi              focus_api.FocusApi
	ChatApi               chat_api.ChatApi
	SearchApi             search_api.SearchApi
	AiApi                 ai_api.AiApi
	DataApi               data_api.DataApi
}

var APP = Api{}
