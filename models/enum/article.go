// models/enum/article.go
package enum

type ArticleStatus int8

const (
	ArticleDraft ArticleStatus = iota + 1 // 草稿
	ArticleExamine
	ArticlePublished // 已发布
	ArticleFail
)
