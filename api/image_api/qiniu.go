// api/image_api/qiniu.go
package image_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"server/common/res"
	"server/global"
	"server/service/qiniu_service"
)

type QiniuGenTokenResponse struct {
	Token  string `json:"token"`
	Key    string `json:"key"`
	Region string `json:"region"`
	URL    string `json:"url"`
	Size   int    `json:"size"`
}

func (ImageApi) QiNiuGenToken(c *gin.Context) {
	q := global.Config.QiNiu
	if !q.Enable {
		res.FailWithMsg("未启用七牛云配置", c)
		return
	}
	// 获取token
	token, err := qiniu_service.GenToken()
	if err != nil {
		res.FailWithError(err, c)
		return
	}
	uid := uuid.New().String()
	key := fmt.Sprintf("%s/%s.png", q.Prefix, uid)
	url := fmt.Sprintf("%s/%s", q.Uri, key)
	res.OkWithData(QiniuGenTokenResponse{
		Token:  token,
		Key:    key,
		Region: q.Region,
		URL:    url,
		Size:   q.Size,
	}, c)
}
