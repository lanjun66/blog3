// utils/xss/enter.go
package xss

import (
	"bytes"
	"github.com/PuerkitoBio/goquery"
)

func XssFilter(content string) (newContent string) {
	contentDoc, err := goquery.NewDocumentFromReader(bytes.NewReader([]byte(content)))
	if err != nil {
		return
	}
	contentDoc.Find("script").Remove()
	contentDoc.Find("img").Remove()
	contentDoc.Find("iframe").Remove()
	newContent = contentDoc.Text()
	return
}
