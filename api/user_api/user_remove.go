// api/user_api/user_remove.go
package user_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
)

func (UserApi) UserRemoveView(c *gin.Context) {
	cr := middleware.GetBind[models.RemoveRequest](c)
	var list []models.User
	global.DB.Find(&list, "id in ?", cr.IDList)
	if len(list) > 0 {
		err := global.DB.Delete(&list).Error
		if err != nil {
			res.FailWithMsg("删除失败", c)
			return
		}
	}
	res.OkWithMsg(fmt.Sprintf("删除成功,删除%d条", len(list)), c)
}
