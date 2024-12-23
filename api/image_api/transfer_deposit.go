// api/image_api/transfer_deposit.go
package image_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"io"
	"net/http"
	"os"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/utils"
)

type TransferDepositRequest struct {
	Url string `json:"url" binding:"required"`
}

func (ImageApi) TransferDepositView(c *gin.Context) {
	cr := middleware.GetBind[TransferDepositRequest](c)
	response, err := http.Get(cr.Url)
	if err != nil {
		res.FailWithMsg("图片请求错误", c)
		return
	}
	byteData, _ := io.ReadAll(response.Body)
	hash := utils.Md5(byteData)
	fmt.Println(response.Header.Get("Content-type"))
	filePath := fmt.Sprintf("upload/%s/%s.png", global.Config.Upload.UploadDir, hash)
	err = os.WriteFile(filePath, byteData, 0666)
	if err != nil {
		logrus.Error(err)
		res.FailWithMsg("图片保存失败", c)
		return
	}
	res.OkWithMsg("/"+filePath, c)
}
