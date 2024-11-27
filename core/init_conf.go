package core

import (
	"fmt"
	"gopkg.in/yaml.v2"
	"os"
)

var configPath = "setting.yaml"

type System struct {
	Ip   string `yaml:"ip"`
	Port int    `yaml:"port"`
}
type Config struct {
	System System `yaml:"system"`
}

// ReadConf读取yaml配置文件
func ReadConf() {
	confData, err := os.ReadFile(configPath)
	if err != nil {
		panic(err)
	}
	var config Config
	err = yaml.Unmarshal(confData, &config)
	if err != nil {
		panic(fmt.Sprintf("yaml配置文件格式错误%s", err))
	}
	fmt.Println(config)
}
