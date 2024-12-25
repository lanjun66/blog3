// api/article_api/article_remove_user.go
package article_api

import (
	"github.com/gin-gonic/gin"
	"server/common/res"
	"server/global"
	"server/middleware"
	"server/models"
	"server/utils/jwts"
)

func (ArticleApi) ArticleRemoveUserView(c *gin.Context) {
	cr := middleware.GetBind[models.IDRequest](c)
	claims := jwts.GetClaims(c)
	var article models.Article
	err := global.DB.Take(&article, "user_id = ? and id = ?", claims.UserID, cr.ID).Error
	if err != nil {
		res.FailWithMsg("文章不存在", c)
		return
	}
	err = global.DB.Delete(&article).Error
	if err != nil {
		res.FailWithMsg("文章删除失败", c)
		return
	}

	res.OkWithMsg("文章删除成功", c)
}
