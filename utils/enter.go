// utils/enter.go
package utils

import (
	"crypto/md5"
	"encoding/hex"
)

func InList[T comparable](key T, list []T) bool {
	for _, v := range list {
		if key == v {
			return true
		}
	}
	return false
}

func Md5(data []byte) string {
	md5New := md5.New()
	md5New.Write(data)
	return hex.EncodeToString(md5New.Sum(nil))
}
