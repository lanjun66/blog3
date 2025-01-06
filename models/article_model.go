package models

import (
	_ "embed"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"server/global"
	"server/models/ctype"
	"server/models/enum"
	"server/service/text_service"
	"time"
)

type Article struct {
	Models
	Title        string             `gorm:"type:varchar(32);not null" json:"title"` // 标题
	Abstract     string             `gorm:"type:varchar(256)" json:"abstract"`      // 摘要
	Content      string             `gorm:"type:longtext;not null" json:"content"`  // 正文内容
	CategoryID   *uint              `json:"categoryID"`                             // 分类ID
	Category     *Category          `gorm:"foreignkey:CategoryID" json:"-"`
	Tags         ctype.List         `gorm:"type:longtext" json:"tags"`       // 标签列表，序列化为JSON
	Cover        string             `gorm:"type:varchar(256)" json:"cover"`  // 封面地址
	UserID       uint               `gorm:"not null" json:"userID"`          // 用户ID
	User         User               `gorm:"foreignKey:UserID" json:"-"`      // 用户信息，外键
	LookCount    int                `gorm:"default:0" json:"lookCount"`      // 观看数量
	DiggCount    int                `gorm:"default:0" json:"diggCount"`      // 点赞数量
	CommentCount int                `gorm:"default:0" json:"commentCount"`   // 评论数量
	CollectCount int                `gorm:"default:0" json:"collectCount"`   // 收藏数量
	OpenComment  bool               `gorm:"default:true" json:"openComment"` // 是否开启评论
	Status       enum.ArticleStatus `gorm:"default:0" json:"status"`         // 状态（0-草稿，1-审核中，2-已发布等）
}

//go:embed mappings/article_mapping.json
var articleMapping string

func (Article) Mapping() string {
	return articleMapping
}

func (Article) Index() string {
	return "article_index"
}

func (a *Article) BeforeDelete(tx *gorm.DB) (err error) {
	// 评论
	var commentList []Comment
	global.DB.Find(&commentList, "article_id = ?", a.ID).Delete(&commentList)
	// 点赞
	var diggList []ArticleDigg
	global.DB.Find(&diggList, "article_id = ?", a.ID).Delete(&diggList)
	// 收藏
	var collectList []UserArticleCollect
	global.DB.Find(&collectList, "article_id = ?", a.ID).Delete(&collectList)
	// 置顶
	var topList []UserTopArticle
	global.DB.Find(&topList, "article_id = ?", a.ID).Delete(&topList)
	// 浏览
	var lookList []UserArticleWatchHistory
	global.DB.Find(&lookList, "article_id = ?", a.ID).Delete(&lookList)
	logrus.Infof("共删除关联评论 %d 条", len(commentList))
	logrus.Infof("共删除关联点赞 %d 条", len(diggList))
	logrus.Infof("共删除关联收藏 %d 条", len(collectList))
	logrus.Infof("共删除关联置顶 %d 条", len(topList))
	logrus.Infof("共删除关联浏览 %d 条", len(lookList))
	return
}

func (a *Article) AfterCreate(tx *gorm.DB) (err error) {
	// 创建文章之后的钩子函数
	// 只有发布中的文章才会放到全文搜索
	if a.Status != enum.ArticlePublished {
		return nil
	}
	textList := text_service.MdContentTransformation(a.ID, a.Title, a.Content)
	var list []TextModel
	if len(textList) == 0 {
		return nil
	}
	for _, model := range textList {
		list = append(list, TextModel{
			ArticleID: model.ArticleID,
			Head:      model.Head,
			Body:      model.Body,
		})
	}
	err = tx.Create(&list).Error
	if err != nil {
		logrus.Error(err)
		return nil
	}
	return nil
}

func (a *Article) AfterDelete(tx *gorm.DB) (err error) {
	// 删除之后
	var textList []TextModel
	tx.Find(&textList, "article_id = ?", a.ID)
	if len(textList) > 0 {
		logrus.Infof("删除全文记录 %d", len(textList))
		tx.Delete(&textList)
	}
	return nil
}

func (a *Article) AfterUpdate(tx *gorm.DB) (err error) {
	a.AfterDelete(tx)
	a.AfterCreate(tx)
	return nil
}

// 文章点赞表

type ArticleDigg struct {
	Models
	UserID    uint      `gorm:"uniqueIndex:idx_name" json:"userID"`
	User      User      `gorm:"foreignKey:UserID" json:"-"` // 用户信息，外键
	ArticleID uint      `gorm:"uniqueIndex:idx_name" json:"articleID"`
	Article   Article   `gorm:"foreignKey:ArticleID" json:"-"`   // 文章信息，外键
	CreateAt  time.Time `gorm:"autoCreateTime" json:"createAt" ` // 点赞的时间
}
