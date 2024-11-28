package main

import (
	"fmt"
	"server/core"
)

func main() {
	core.InitIPDB()
	fmt.Println(core.GetIpAddr("175.0.201.207"))
	fmt.Println(core.GetIpAddr("39.144.109.31"))
	fmt.Println(core.GetIpAddr("1.85.249.157"))
	fmt.Println(core.GetIpAddr("125.124.62.41"))
}
