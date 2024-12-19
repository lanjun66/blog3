// testdata/struct_map.go
package main

import (
	"fmt"
	"reflect"
)

type UserInfoUpdateRequest struct {
	Username      *string   `json:"username" s-u:"username"`
	Nickname      *string   `json:"nickname" s-u:"nickname"`
	Abstract      *string   `json:"abstract" s-u:"abstract"`
	Avatar        *string   `json:"avatar" s-u:"avatar"` // 头像
	LikeTags      *[]string `json:"likeTags" s-u-c:"like_tags"`
	PublicCollect *bool     `json:"publicCollect" s-u-c:"public_collect"` // 公开收藏
	PublicFollow  *bool     `json:"publicFollow" s-u-c:"public_follow"`   // 公开关注
	PublicFans    *bool     `json:"publicFans" s-u-c:"public_fans"`       // 公开我的粉丝
	HomeStyleID   *uint     `json:"homeStyleID" s-u-c:"home_style_id"`    // 主页样式id

}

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
			mp[tag] = val.Elem().Interface()
			continue
		}
		mp[tag] = val.Interface()
	}
	return
}
func main() {
	var name = "law"
	var pubilcFans = true
	var cr = UserInfoUpdateRequest{
		Nickname:   &name,
		PublicFans: &pubilcFans,
	}
	fmt.Println(StructToMap(cr, "s-u"))
	fmt.Println(StructToMap(cr, "s-u-c"))
}
