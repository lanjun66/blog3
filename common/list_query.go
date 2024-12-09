// common/list_query.go
package common

import (
	"fmt"
	"gorm.io/gorm"
	"server/global"
)

type PageInfo struct {
	Limit int    `form:"limit"`
	Page  int    `form:"page"`
	Key   string `form:"key"`
	Order string `form:"order"` // 前端可以覆盖
}

func (p PageInfo) GetPage() int {
	if p.Page > 20 || p.Page < 1 {
		return 1
	}
	return p.Page
}

func (p PageInfo) GetLimit() int {
	if p.Limit > 100 || p.Limit < 1 {
		return 10
	}
	return p.Limit
}

func (p PageInfo) GetOffset() int {
	return (p.GetPage() - 1) * p.GetLimit()
}

type Options struct {
	PageInfo     PageInfo
	Likes        []string
	Preloads     []string
	Where        *gorm.DB
	Debug        bool
	DefaultOrder string `form:"order"`
}

func ListQuery[T any](model T, options Options) (list []T, count int, err error) {
	// 基础查询
	query := global.DB.Model(model).Where(model)
	// 日志
	if options.Debug {
		query = query.Debug()
	}
	// 模糊匹配
	if len(options.Likes) > 0 && options.PageInfo.Key != "" {
		likes := global.DB.Where("")
		for _, like := range options.Likes {
			likes.Or(fmt.Sprintf("%s LIKE ?", like), "%"+options.PageInfo.Key+"%")
		}
		query = query.Where(likes)
	}
	// 定制化查询
	if options.Where != nil {
		query = query.Where(options.Where)
	}
	// 预加载
	for _, preload := range options.Preloads {
		query = query.Preload(preload)
	}
	// 查总数
	var _c int64
	global.DB.Model(model).Count(&_c)
	count = int(_c)

	// 分页
	limit := options.PageInfo.GetLimit()
	offset := options.PageInfo.GetOffset()

	// 排序
	if options.PageInfo.Order != "" {
		// 在外层配置
		query = query.Order(options.PageInfo.Order)
	} else {
		if options.DefaultOrder != "" {
			query = query.Order(options.DefaultOrder)
		}
	}

	err = query.Offset(offset).Limit(limit).Find(&list).Error
	return
}
