// api/banner_api/enter.go
package banner_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/common"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
)

type BannerApi struct{}

type BannerCreateReq struct {
	Cover string `json:"cover" binding:"required"`
	Href  string `json:"href"`
	Show  bool   `json:"show"`
	Type  int8   `json:"type" binding:"required,oneof=1 2"`
}

func (BannerApi) BannerCreateView(c *gin.Context) {
	var cr BannerCreateReq
	if err := c.ShouldBindJSON(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	err := global.DB.Create(&models.Banner{
		Cover: cr.Cover,
		Href:  cr.Href,
		Show:  cr.Show,
		Type:  cr.Type,
	}).Error
	if err != nil {
		res.FailWithError(err, c)
		return
	}
	middleware.CacheClose(middleware.CacheBannerPrefix)
	res.OkWithMsg("添加Banner成功", c)
}

type BannerListReq struct {
	common.PageInfo
	Show bool `form:"show"`
	Type int8 `form:"type"`
}

func (BannerApi) BannerListView(c *gin.Context) {
	var cr BannerListReq
	c.ShouldBindQuery(&cr)
	list, count, _ := common.ListQuery(models.Banner{
		Show: cr.Show,
		Type: cr.Type,
	}, common.Options{
		PageInfo: cr.PageInfo,
	})
	res.OkWithList(list, count, c)
}

func (BannerApi) BannerRemoveList(c *gin.Context) {
	var cr models.RemoveRequest
	if err := c.ShouldBindJSON(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	var list []models.Banner
	global.DB.Find(&list, "id in ?", cr.IDList)

	if len(list) > 0 {
		global.DB.Delete(&list)
		middleware.CacheClose(middleware.CacheBannerPrefix)
	}
	res.OkWithMsg(fmt.Sprintf("删除banner%d个，成功删除%d个", len(cr.IDList), len(list)), c)
}

func (BannerApi) BannerUpdateList(c *gin.Context) {
	var id models.IDRequest
	if err := c.ShouldBindUri(&id); err != nil {
		res.FailWithError(err, c)
		return
	}
	var cr BannerCreateReq
	if err := c.ShouldBindJSON(&cr); err != nil {
		res.FailWithError(err, c)
		return
	}
	var model models.Banner
	err := global.DB.Take(&model, id.ID).Error
	if err != nil {
		res.FailWithMsg("不存在的banner", c)
		return
	}
	err = global.DB.Model(&model).Updates(map[string]interface{}{
		"show":  cr.Show,
		"cover": cr.Cover,
		"href":  cr.Href,
	}).Error
	if err != nil {
		res.FailWithError(err, c)
		return
	}
	middleware.CacheClose(middleware.CacheBannerPrefix)
	res.OkWithMsg("banner更新成功", c)
}
