// utils/file/enter.go
package file

import (
	"errors"
	"server/global"
	"server/utils"
	"strings"
)

func ImageSuffix(filename string) (suffix string, err error) {
	_list := strings.Split(filename, ".")
	if len(_list) == 1 {
		err = errors.New("错误文件名")
		return
	}
	// 取最后一个. 即后缀
	suffix = _list[len(_list)-1]
	if !utils.InList(suffix, global.Config.Upload.WhiteList) {
		err = errors.New("文件非法")
		return
	}
	return suffix, nil
}
