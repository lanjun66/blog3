package core

import (
	"fmt"
	"gopkg.in/yaml.v2"
	"os"
	"server/conf"
	"server/flags"
)

// var configPath = "setting.yaml"

// ReadConf读取yaml配置文件
func ReadConf() (c *conf.Config) {
	confData, err := os.ReadFile(flags.FlagOptions.File)
	if err != nil {
		panic(err)
	}
	c = new(conf.Config)
	err = yaml.Unmarshal(confData, c)
	if err != nil {
		panic(fmt.Sprintf("yaml配置文件格式错误%s", err))
	}
	fmt.Printf("读取配置文件%s 成功\n", flags.FlagOptions.File)
	return
}
