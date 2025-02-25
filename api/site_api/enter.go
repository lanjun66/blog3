// api/site_api/enter.go
package site_api

import (
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"os"
	"server/common/res"
	"server/conf"
	"server/core"
	"server/global"
	"server/middleware"
	"server/service/redis_service/redis_site"
)

type SiteApi struct {
}

type SiteInfoRequest struct {
	Name string `uri:"name"`
}

func (SiteApi) SiteInfoQQView(c *gin.Context) {
	res.OkWithData(global.Config.QQ.Url(), c)
}

type AiResponse struct {
	Enable   bool   `json:"enable"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Abstract string `json:"abstract"`
}

func (SiteApi) SiteInfoAiView(c *gin.Context) {
	res.OkWithData(AiResponse{
		Enable:   global.Config.Ai.Enable,
		Nickname: global.Config.Ai.NickName,
		Avatar:   global.Config.Ai.Avatar,
		Abstract: global.Config.Ai.Abstract,
	}, c)
}

type Ai struct {
	Enable bool `json:"enable"`
}
type QiNiu struct {
	Enable bool `json:"enable"`
}

type SiteInfoResponse struct {
	QiNiu QiNiu `json:"qiNiu"`
	Ai    Ai    `json:"ai"`
	conf.Site
}

// SiteInfoView 处理一个获取站点信息的接口请求：
// 记录登录成功和失败的日志行为
func (SiteApi) SiteInfoView(c *gin.Context) {
	//log_service.NewLoginSuccess(c, enum.PwdLoginType)
	//log_service.NewLoginFail(c, enum.PwdLoginType, "用户不存在", "lanjun", "123")
	var cr SiteInfoRequest
	if err := c.ShouldBindUri(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	if cr.Name == "site" {
		global.Config.Site.About.Version = global.VERSION
		redis_site.SetFlow()
		res.OkWithData(SiteInfoResponse{
			Site: global.Config.Site,
			QiNiu: QiNiu{
				Enable: global.Config.QiNiu.Enable,
			},
			Ai: Ai{
				Enable: global.Config.Ai.Enable,
			},
		}, c)
		return
	}
	// 判断角色是不是管理员
	middleware.AdminMiddleware(c)
	_, ok := c.Get("claims")
	if !ok {
		return
	}
	var data any
	switch cr.Name {
	case "email":
		rep := global.Config.Email
		rep.AuthCode = "***********"
		data = rep
	case "qq":
		rep := global.Config.QQ
		rep.AppKey = "***********"
		data = rep
	case "qiNiu":
		rep := global.Config.QiNiu
		rep.SecretKey = "***********"
		data = rep
	case "ai":
		rep := global.Config.Ai
		rep.SecretKey = "***********"
		data = rep
	default:
		res.FailWithMsg("不存在的配置", c)
	}

	res.OkWithData(data, c)
	return
}

// SiteUpdateRequest结构体，用于表示站点更新请求的参数。
// Name 字段：
// json:"name"：定义了 JSON 的字段名称为 name。
// binding:"required"：表示该字段是必填项。如果请求体中没有 name 字段，Gin 会进行校验并返回绑定错误。

type SiteUpdateRequest struct {
	Name string `json:"name" binding:"required"`
	Age  int    `json:"age" binding:"required" label:"年龄"`
}

// SiteUpdateView 处理站点更新请求时，提供详细的日志信息，方便调试、排查问题并返回响应。
func (SiteApi) SiteUpdateView(c *gin.Context) {
	//log := log_service.GetLog(c)
	var cr SiteInfoRequest
	if err := c.ShouldBindUri(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	var rep any
	var err error
	switch cr.Name {
	case "site":
		var data conf.Site
		err = c.ShouldBindJSON(&data)
		rep = data
	case "email":
		var data conf.Email
		err = c.ShouldBindJSON(&data)
		rep = data
	case "qq":
		var data conf.QQ
		err = c.ShouldBindJSON(&data)
		rep = data
	case "qiNiu":
		var data conf.QiNiu
		err = c.ShouldBindJSON(&data)
		rep = data
	case "ai":
		var data conf.Ai
		err = c.ShouldBindJSON(&data)
		rep = data
	default:
		res.FailWithMsg("不存在的配置", c)
		return
	}
	if err != nil {
		res.FailWithError(err, c)
		return
	}

	switch s := rep.(type) {
	case conf.Site:

		// 判断站点信息更新到前端部分
		err = UpdateSite(s)
		if err != nil {
			res.FailWithError(err, c)
			return
		}
		global.Config.Site = s
	case conf.Email:
		if s.AuthCode == "***********" {
			s.AuthCode = global.Config.Email.AuthCode
		}
		global.Config.Email = s
	case conf.QQ:
		if s.AppKey == "***********" {
			s.AppKey = global.Config.QQ.AppKey
		}
		global.Config.QQ = s
	case conf.QiNiu:
		if s.SecretKey == "***********" {
			s.SecretKey = global.Config.QiNiu.SecretKey
		}
		global.Config.QiNiu = s
	case conf.Ai:
		if s.SecretKey == "***********" {
			s.SecretKey = global.Config.Ai.SecretKey
		}
		global.Config.Ai = s
	}
	core.SetConf()
	// 改配置文件
	res.OkWithMsg("更新站点配置成功", c)
	return
}

func UpdateSite(site conf.Site) error {
	if site.Project.Icon == "" && site.Project.Title == "" && site.Project.WebPath == "" &&
		site.Seo.Keywords == "" && site.Seo.Description == "" {
		return nil
	}
	if site.Project.WebPath == "" {
		return errors.New("请配置前端地址")
	}
	file, err := os.Open(site.Project.WebPath)
	if err != nil {
		return errors.New(fmt.Sprintf("%s 文件不存在", site.Project.WebPath))
	}
	doc, err := goquery.NewDocumentFromReader(file)
	if err != nil {
		logrus.Errorf("goquery 解析失败 %v", err)
		return errors.New("文件解析失败")
	}
	if site.Project.Title != "" {
		doc.Find("title").SetText(site.Project.Title)
	}
	if site.Project.Icon != "" {
		selection := doc.Find("link[rel='icon'] ")
		if selection.Length() > 0 { // 有就修改
			selection.SetAttr("href", site.Project.Icon)
		} else { // 没有就创建
			doc.Find("head").AppendHtml(fmt.Sprintf("<link rel=\"icon\" href=\"/%s\">", site.Project.Icon))
		}
	}
	if site.Seo.Keywords != "" {
		selection := doc.Find(" meta[name ='keywords'] ")
		if selection.Length() > 0 {
			selection.SetAttr("content", site.Seo.Keywords)
		} else {
			doc.Find("head").AppendHtml(fmt.Sprintf("<meta name=\"keywords\" content=\"%s\">", site.Seo.Keywords))
		}
	}
	if site.Seo.Description != "" {
		selection := doc.Find(" meta[name ='description'] ")
		if selection.Length() > 0 {
			selection.SetAttr("content", site.Seo.Description)
		} else {
			doc.Find("head").AppendHtml(fmt.Sprintf("<meta name=\"description\" content=\"%s\">", site.Seo.Description))
		}
	}
	html, err := doc.Html()
	if err != nil {
		logrus.Errorf("生成html失败 %v", err)
		return errors.New("生成html失败")
	}

	err = os.WriteFile(site.Project.WebPath, []byte(html), 0666)
	if err != nil {
		logrus.Errorf("文件写入失败 %v", err)
		return errors.New("文件写入失败")
	}
	return nil
}
