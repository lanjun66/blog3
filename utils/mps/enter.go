// utils/mps/enter.go
package mps

import (
	"encoding/json"
	"reflect"
)

// StructToMap 的目标是将 结构体的字段转换成一个 map[string]any 类型的映射
func StructToMap(data any, t string) (mp map[string]any) {
	mp = make(map[string]any)
	v := reflect.ValueOf(data)
	for i := 0; i < v.NumField(); i++ {
		val := v.Field(i)
		tag := v.Type().Field(i).Tag.Get(t)
		if tag == "" || tag == "_" {
			continue
		}
		if val.IsNil() {
			continue
		}
		if val.Kind() == reflect.Ptr {
			v1 := val.Elem().Interface()
			if val.Elem().Kind() == reflect.Slice {
				byteData, _ := json.Marshal(v1)
				mp[tag] = string(byteData)
			} else {
				mp[tag] = v1
			}
			continue
		}
		mp[tag] = val.Interface()
	}
	return
}
