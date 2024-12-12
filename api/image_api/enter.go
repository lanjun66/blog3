// api/image_api/enter.go
package image_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/models"
	"server/service/log_service"
)

type ImageApi struct {
}

type ImageListResponse struct {
	models.Image
	WebPath string `json:"webPath"`
}

func (ImageApi) ImageListView(c *gin.Context) {
	var cr common.PageInfo
	c.ShouldBindQuery(&cr)
	_list, count, _ := common.ListQuery(models.Image{}, common.Options{
		PageInfo: cr,
		Likes:    []string{"filename"},
	})
	var list = make([]ImageListResponse, 0)
	for _, model := range _list {
		list = append(list, ImageListResponse{
			Image:   model,
			WebPath: model.WebPath(),
		})
	}
	res.OkWithList(list, count, c)
}

func (ImageApi) ImageRemoveView(c *gin.Context) {
	var cr models.RemoveRequest
	if err := c.ShouldBindJSON(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	log := log_service.GetLog(c)
	log.ShowRequest()
	log.ShowResponse()
	var imageList []models.Image
	global.DB.Find(&imageList, "id in ? ", cr.IDList)
	var SuccessCount, errCount int64
	if len(imageList) > 0 {
		SuccessCount = global.DB.Delete(&imageList).RowsAffected

	}
	errCount = int64(len(imageList)) - SuccessCount
	msg := fmt.Sprintf("操作成功，成功删除%d张，失败删除%d张", SuccessCount, errCount)
	res.OkWithMsg(msg, c)
}
