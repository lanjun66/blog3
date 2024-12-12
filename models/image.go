// models/image.go
package models

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"os"
)

type Image struct {
	Models
	Filename string `gorm:"size:64" json:"filename"`
	Path     string `gorm:"size:256" json:"path"`
	Size     int64  `json:"size"`
	Hash     string `gorm:"size:32" json:"hash"`
}

func (i Image) WebPath() string {
	return fmt.Sprintf("/" + i.Path)
}

func (i Image) BeforeDelete(tx *gorm.DB) error {

	err := os.Remove(i.Path)
	if err != nil {
		logrus.Warnf("文件删除失败%v", err)
	}
	return nil
}
