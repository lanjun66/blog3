// testdata/goquery.go
package main

import (
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"os"
)

func main() {
	reader, err := os.Open("upload/index.html")
	if err != nil {
		fmt.Println(err)
		return
	}
	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		fmt.Println(err)
		return
	}
	selection := doc.Find("title")
	doc.Find("head").AppendHtml(" <meta http-equiv=\"X-UA1-Compatible\" content=\"IE=edge,chrome=1\"/>")
	//fmt.Println(selection.Text())
	selection.SetText("蓝骏瞎说")
	selection.SetAttr("", "")
	html, err := doc.Html()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(html)
}
