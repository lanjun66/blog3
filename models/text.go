// models/text.go
package models

type TextModel struct {
	Models
	ArticleID uint   `json:"articleID"`
	Head      string `json:"head"`
	Body      string `json:"body"`
}
