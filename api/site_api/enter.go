// api/site_api/enter.go
package site_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
)

type SiteApi struct {
}

func (SiteApi) SiteInfoView(c *gin.Context) {
	fmt.Println("I am SiteApi")
	c.JSON(200, gin.H{
		"msg": "站点信息",
	})
	return
}
