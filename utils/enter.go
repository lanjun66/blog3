// utils/enter.go
package utils

func InList[T comparable](key T, list []T) bool {
	for _, v := range list {
		if key == v {
			return true
		}
	}
	return false
}
