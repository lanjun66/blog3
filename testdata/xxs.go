// testdata/xxs.go
package main

import (
	"bytes"
	"fmt"
	"github.com/PuerkitoBio/goquery"
)

var md2 = `
# 这是一级标题

> 这是应用

![xxx](0idhdi)
<img src = "x" onerror = "ajshxs" alt = "">
<script>alsj(sss)</script>
<Script>alsj(sss)</script>
`

func main() {
	// 文章正文xss注入
	contentDoc, err := goquery.NewDocumentFromReader(bytes.NewReader([]byte(md2)))
	if err != nil {
		fmt.Println("正文解析错误")
		return
	}
	contentDoc.Find("script").Remove()
	contentDoc.Find("img").Remove()
	contentDoc.Find("iframe").Remove()
	Content := contentDoc.Text()
	fmt.Println(Content)
}
