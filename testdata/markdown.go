// testdata/markdown.go
package main

import (
	"bytes"
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"server/utils/markdown"
)

var md = `
# 这是一级标题

> 这是应用

![xxx](0idhdi)

`

func main() {

	html := markdown.MdToHTML(md)
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader([]byte(html)))
	if err != nil {
		fmt.Println(err)
		return
	}
	htmText := doc.Text()
	fmt.Println(htmText)
}
