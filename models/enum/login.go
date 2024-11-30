// models/enum/login_type.go
package enum

type LogType int8

const (
	LoginLogType  LogType = iota + 1 // 登录日志
	ActionLogType                    // 运行日志
	RunLogType                       // 操作日志
)

type LoginType int8

const (
	PsdLoginType LoginType = iota + 1
	QQLoginType
	EmailLoginType
)
