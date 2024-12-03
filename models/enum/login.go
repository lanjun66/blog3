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
	PwdLoginType LoginType = iota + 1
	QQLoginType
	EmailLoginType
)

type LogLevelType int8

const (
	LogInfoLevel LogLevelType = iota + 1
	LogWarnLevel
	LogErrorLevel
)

func (l LogLevelType) String() string {
	switch l {
	case LogInfoLevel:
		return "Info"
	case LogWarnLevel:
		return "Warn"
	case LogErrorLevel:
		return "Error"
	default:
		return ""
	}
}
