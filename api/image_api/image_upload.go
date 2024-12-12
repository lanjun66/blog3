// api/image_api/image_upload.go
package image_api

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"io/ioutil"
	"server/common/res"
	"server/global"
	"server/models"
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
	var suffix string
	if suffix, err = imageSuffix(filename); err != nil {
		res.FailWithError(err, c)
		return
	}
	// 文件hash
	file, err := fileHeader.Open()
	if err != nil {
		res.FailWithError(err, c)
		return
	}
	byteData, err := ioutil.ReadAll(file)
	hash := utils.Md5(byteData)
	filePath := fmt.Sprintf("upload/%s/%s.%s", global.Config.Upload.UploadDir, hash, suffix)
	// 判断hash是否存在
	var model models.Image
	err = global.DB.Take(&model, "hash = ?", hash).Error
	if err == nil { // 找到hash
		logrus.Infof("上传图片重复 %s <==> %s %s", filename, model.Filename, hash)
		res.Ok(model.WebPath(), "上传成功", c)
		return
	}
	// 入库
	model = models.Image{
		Filename: filename,
		Hash:     hash,
		Size:     fileHeader.Size,
		Path:     filePath,
	}
	err = global.DB.Create(&model).Error
	if err != nil {
		res.FailWithError(err, c)
		return
	}
	c.SaveUploadedFile(fileHeader, filePath)
	res.Ok(model.WebPath(), "图片上传成功", c)
}

func imageSuffix(filename string) (suffix string, err error) {
	_list := strings.Split(filename, ".")
	if len(_list) == 1 {
		err = errors.New("错误文件名")
		return
	}
	// 取最后一个. 即后缀
	suffix = _list[len(_list)-1]
	if !utils.InList(suffix, global.Config.Upload.WhiteList) {
		err = errors.New("文件非法")
		return
	}
	return suffix, nil
}
