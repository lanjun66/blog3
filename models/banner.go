// models/banner.go
package models

type Banner struct {
	Models
	Cover string `json:"cover"` // 图片链接
	Href  string `json:"href"`  // 跳转链接
}
