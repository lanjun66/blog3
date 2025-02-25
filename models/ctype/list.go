// models/ctype/list.go
package ctype

import (
	"database/sql/driver"
	"strings"
)

type List []string

// Scan 实现sql.Scanner 接口，Scan 扫描 value 至 Jsonb
func (l *List) Scan(value interface{}) error {

	val, ok := value.([]uint8)
	if ok {
		if string(val) == "" {
			*l = []string{}
			return nil
		}
		*l = strings.Split(string(val), ",")
	}
	return nil
}

// value 实现 driver.Valuer 接口， value 返回 json value

func (l List) Value() (driver.Value, error) {
	return strings.Join(l, ","), nil
}
