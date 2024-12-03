// api/site_api/enter.go
package site_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/models/enum"
	"server/service/log_service"
	"time"
)

type SiteApi struct {
}

func (SiteApi) SiteInfoView(c *gin.Context) {
	fmt.Println("I am SiteApi")
	log_service.NewLoginSuccess(c, enum.PwdLoginType)
	log_service.NewLoginFail(c, enum.PwdLoginType, "用户不存在", "lanjun", "123")
	c.JSON(200, gin.H{
		"msg": "站点信息",
	})
	return
}

type SiteUpdateRequest struct {
	Name string `json:"name" binding:"required"`
}

func (SiteApi) SiteUpdateView(c *gin.Context) {
	log := log_service.GetLog(c)
	log.ShowRequest()
	log.ShowRequestHeader()
	log.ShowResponseHeader()
	log.ShowResponse()
	log.SetTitle("更新站点")
	log.SetItemInfo("请求时间", time.Now())
	log.SetImage("/xxx/xxx")
	log.SetLink("yaml学习地址", "https://www.baidu.com/")

	var cr SiteUpdateRequest
	if err := c.ShouldBind(&cr); err != nil {
		log.SetError("参数绑定失败", err)
	}
	log.SetItemInfo("结构体", cr)
	log.SetItemInfo("切片1", []int{5, 2, 3})
	log.SetItemInfo("切片2", []string{"a", "b", "c", "d"})
	log.SetItemInfo("数字", 123)
	log.SetItemInfo("字符串", "nihao")
	//id := log.Save()
	c.JSON(200, gin.H{
		"code": 0,
		"msg":  "success",
		"data": 1,
	})
	return
}
