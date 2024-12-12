// api/image_api/image_upload.go
package image_api

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/utils"
	"strings"
)

func (ImageApi) ImageUploadView(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		res.FailWithError(err, c)
		return
	}
	// 文件大小判断
	s := global.Config.Upload.Size
	if fileHeader.Size > s*1024*1024 {
		res.FailWithMsg(fmt.Sprintf("文件大小大于%dMb", s), c)
		return
	}
	// 后缀判断
	filename := fileHeader.Filename
	if err = imageSuffix(filename); err != nil {
		res.FailWithError(err, c)
		return
	}

	filePath := fmt.Sprintf("upload/image/%s", fileHeader.Filename)
	c.SaveUploadedFile(fileHeader, filePath)
	res.Ok("/"+filePath, "图片上传成功", c)
}

func imageSuffix(filename string) (err error) {
	_list := strings.Split(filename, ".")
	if len(_list) == 1 {
		return errors.New("错误文件名")
	}
	// 取最后一个. 即后缀
	suffix := _list[len(_list)-1]
	if !utils.InList(suffix, global.Config.Upload.WhiteList) {
		return errors.New("文件非法")
	}
	return
}
