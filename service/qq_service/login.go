// service/qq_service/login.go
package qq_service

import (
	"encoding/json"
	"github.com/pkg/errors"
	"io"
	"net/http"
	"net/url"
	"server/global"
	"strings"
)

type AccessTokenType struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	OpenId       string `json:"openid"`
	RefreshToken string `json:"refresh_token"`
}

type UserInfo struct {
	Ret             int    `json:"ret"`
	Msg             string `json:"msg"`
	IsLost          int    `json:"is_lost"`
	Nickname        string `json:"nickname"`
	Gender          int    `json:"gender"`
	GenderType      int    `json:"gender_type"`
	Province        string `json:"province"`
	Year            string `json:"year"`
	Figureurl       string `json:"figureurl"`
	Figureurl1      string `json:"figureurl_1"`
	Figureurl2      string `json:"figureurl_2"`
	FigureurlQq1    string `json:"figureurl_qq_1"`
	FigureurlQq2    string `json:"figureurl_qq_2"`
	FigureurlQq     string `json:"figureurl_qq"`
	IsYellowVip     string `json:"is_yellow_vip"`
	Vip             string `json:"vip"`
	YellowVipLevel  string `json:"yellow_vip_level"`
	Level           string `json:"level"`
	IsYellowYearVip string `json:"is_yellow_year_vip"`
}

type QQUserInfo struct {
	OpenID   string `json:"openID"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

func GetUserInfo(code string) (info QQUserInfo, err error) {
	at, err := getAccessToken(code)
	if err != nil {
		return
	}
	u, err := getUserInfo(at)
	if err != nil {
		return
	}
	return QQUserInfo{
		OpenID:   at.OpenId,
		Nickname: u.Nickname,
		Avatar:   u.FigureurlQq,
	}, nil
}

func getUserInfo(at AccessTokenType) (useinfo UserInfo, err error) {
	qq := global.Config.QQ
	baseUrl, _ := url.Parse("https://graph.qq.com/user/get_user_info")
	p := url.Values{}
	p.Add("access_token", at.AccessToken)
	p.Add("oauth_consumer_key", qq.AppID)
	p.Add("access_token", at.OpenId)
	baseUrl.RawQuery = p.Encode()
	resp, err := http.Get(baseUrl.String())
	if err != nil {
		return
	}
	byData, _ := io.ReadAll(resp.Body)
	err = json.Unmarshal(byData, &useinfo)
	if err != nil {
		return
	}
	if useinfo.Ret != 0 {
		err = errors.New(useinfo.Msg)
		return
	}
	return
}

func getAccessToken(code string) (at AccessTokenType, err error) {
	qq := global.Config.QQ
	baseUrl, _ := url.Parse("https://graph.qq.com/oauth2/token")
	p := url.Values{}
	p.Add("code", code)
	p.Add("grant_type", "authorization_code")
	p.Add("client_id", qq.AppID)
	p.Add("client_secret", qq.AppKey)
	p.Add("redirect_uri", qq.RedirectUrl)
	p.Add("fmt", "authorization_code")
	p.Add("need_openid", "1")
	baseUrl.RawQuery = p.Encode()
	resp, err := http.Get(baseUrl.String())
	if err != nil {
		return
	}

	byData, _ := io.ReadAll(resp.Body)
	err = json.Unmarshal(byData, &at)
	if err != nil {
		return
	}
	if at.AccessToken == "" {
		if strings.Contains(string(byData), "code is reused error ") {
			err = errors.New("code失效")
			return
		}
		if strings.Contains(string(byData), "client_secret is wrong ") {
			err = errors.New("secret错误")
			return
		}
		err = errors.New("获取AccessToken失败")
		return
	}
	return
}
