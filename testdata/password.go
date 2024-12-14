// testdata/password.go
package main

import (
	"fmt"
	"server/utils/pwd"
)

func main() {
	p, _ := pwd.GenerateFromPassword("123456")
	fmt.Println(p)
	fmt.Println(pwd.CompareHashAndPassword(p, "123456"))
}
