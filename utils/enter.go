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

// Unique 切片去重
func Unique[T comparable](ss []T) []T {
	size := len(ss)
	if size == 0 {
		return []T{}
	}
	newSlice := make([]T, size)
	m1 := make(map[T]bool)
	for _, v := range ss {
		if _, ok := m1[v]; !ok {
			m1[v] = true
			newSlice = append(newSlice, v)
		}
	}
	return newSlice
}
