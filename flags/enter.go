package flags

import (
	"flag"
	"os"
	"server/flags/flag_user"
)

/*
Options结构体说明

File：用来指定配置文件的路径。
DB：表示是否执行数据库迁移操作。
Version：表示是否显示版本信息。
*/
type Options struct {
	File    string
	DB      bool
	Version bool
	Type    string
	Sub     string
	ES      bool
}

var FlagOptions = new(Options)

/*
func Parse() 函数说明
// 定义一个字符串类型的命令行标志 "-f" 或 "--f"，并将其值存储到 FlagOptions.File 中
// 默认值为 "setting.yaml"，如果用户没有提供该标志，则使用默认值
// "配置文件" 是该标志的描述信息，在命令行帮助中显示

// 定义一个布尔类型的命令行标志 "-db" 或 "--db"，并将其值存储到 FlagOptions.DB 中
// 默认值为 false，表示是否执行数据库迁移
// "数据库迁移" 是该标志的描述信息，在命令行帮助中显示

// 定义一个布尔类型的命令行标志 "-v" 或 "--v"，并将其值存储到 FlagOptions.DB 中
// 默认值为 false，表示是否显示版本信息
// "版本" 是该标志的描述信息，在命令行帮助中显示
// 这里有一个问题，"v" 标志应该绑定到 Version 字段，而不是 DB 字段
*/
func Parse() {
	flag.StringVar(&FlagOptions.File, "f", "setting.yaml", "配置文件")
	flag.BoolVar(&FlagOptions.DB, "db", false, "数据库迁移")
	flag.BoolVar(&FlagOptions.DB, "v", false, "版本")
	flag.StringVar(&FlagOptions.Type, "t", "", "类型")
	flag.StringVar(&FlagOptions.Sub, "s", "", "子类")
	flag.BoolVar(&FlagOptions.ES, "es", false, "创建索引")
	flag.Parse()
}

func Run() {
	if FlagOptions.DB { // 执行数据库迁移
		FlagDB()
		os.Exit(0)
	}
	if FlagOptions.ES { // 执行数据库迁移
		EsIndex()
		os.Exit(0)
	}
	switch FlagOptions.Type {
	case "user":
		u := flag_user.FlagUser{}
		switch FlagOptions.Sub {
		case "create":
			u.Create()
			os.Exit(0)
		}
	}
}
