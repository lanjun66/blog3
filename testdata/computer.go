// testdata/computer.go
package main

import (
	"fmt"
	"server/utils/computer"
)

func main() {
	fmt.Println(computer.GetCpuPercent())
	fmt.Println(computer.GetMemPercent())
	fmt.Println(computer.GetDiskPercent())
}
