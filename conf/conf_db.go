package conf

import (
	"fmt"
)

type DB struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Dbname   string `yaml:"dbname"`
	Debug    bool   `yaml:"debug"`  // 打印全部日志
	Source   string `yaml:"source"` // 数据库的源 mysql pgsql
	Timeout  string `yaml:"timeout"`
}

func (d DB) DSN() string {
	return fmt.Sprintf(fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local&timeout=%s", d.Username, d.Password, d.Host, d.Port, d.Dbname, d.Timeout))
}

// func (d DB) Empty() 配置为空时，不进行连接
func (d DB) Empty() bool {
	return d.Username == "" && d.Password == "" && d.Host == "" && d.Port == 0
}

func (d DB) Addr() string {
	return fmt.Sprintf("%s:%d", d.Host, d.Port)
}
