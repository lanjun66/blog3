// models/log.go
package models

import "server/models/enum"

type Log struct {
	Models
	LogType     enum.LogType      `json:"logType"` // 日志类型 1 2 3
	Title       string            `gorm:"size:64" json:"title"`
	Content     string            `json:"content"`
	Level       enum.LogLevelType `json:"level"`  // 日志级别 1 2 3
	UserID      uint              `json:"userID"` // 用户id
	User        User              `gorm:"foreignKey:UserID" json:"-"`
	IP          string            `gorm:"size:32" json:"ip"`
	Addr        string            `gorm:"size:64" json:"addr"`
	IsRead      bool              `json:"isRead"`                  // 是否读取
	LoginStatus bool              `json:"loginStatus"`             // 登录状态
	Username    string            `gorm:"size:32" json:"username"` // 登录用户的日志名
	Password    string            `gorm:"size:32" json:"password"` // 登录用户的密码
	LoginType   enum.LoginType    `json:"loginType"`               // 登录类型
	ServiceName string            `gorm:"size:32" json:"serviceName"`
}
