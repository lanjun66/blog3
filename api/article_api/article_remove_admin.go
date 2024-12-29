// api/article_api/article_remove_admin.go
package article_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/service/message_service"
)

func (ArticleApi) ArticleRemoveAdminView(c *gin.Context) {
	cr := middleware.GetBind[models.RemoveRequest](c)
	var list []models.Article
	global.DB.Find(&list, "id in ?", cr.IDList)
	if len(list) > 0 {
		for _, model := range list {
			go message_service.InsertSystemMessage(model.UserID, "管理员删除了你的文章", fmt.Sprintf("%s 内容不符合社区规范", model.Title), "", "")
		}
		err := global.DB.Delete(&list).Error
		if err != nil {
			res.FailWithMsg("文章删除失败", c)
			return
		}
	}
	res.OkWithMsg(fmt.Sprintf("文章删除成功,删除%d条", len(list)), c)
}
