// service/log_service/runtime_log.go
package log_service

import (
	"encoding/json"
	"fmt"
	e "github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"reflect"
	"server/global"
	"server/models"
	"server/models/enum"
	"strings"
	"time"
)

type RuntimeLog struct {
	level           enum.LogLevelType
	title           string
	itemList        []string
	serviceName     string
	runtimeDataType RuntimeDataType
}

func (ac *RuntimeLog) Save() {
	ac.SetNowTime()
	// 判断创建还是更新
	var log models.Log

	global.DB.Find(&log, fmt.Sprintf("service_name= ? and log_type = ? and created_at >= date_sub(now(), %s)",
		ac.runtimeDataType.GetSqlTime()), ac.serviceName, enum.RunLogType)
	content := strings.Join(ac.itemList, "\n")
	if log.ID != 0 {
		// 更新
		c := strings.Join(ac.itemList, "\n")
		newContent := log.Content + "\n" + c
		global.DB.Model(&log).Updates(map[string]any{
			"content": newContent,
		})
		ac.itemList = []string{}
		return
	}
	err := global.DB.Create(&models.Log{
		LogType:     enum.RunLogType,
		Content:     content,
		Title:       ac.title,
		Level:       ac.level,
		ServiceName: ac.serviceName,
	}).Error
	if err != nil {
		logrus.Errorf("创建运行日志错误:%v", err)
	}
	ac.itemList = []string{}
}

type RuntimeDataType int8

const (
	RuntimeDataHour RuntimeDataType = iota + 1
	RuntimeDataDay
	RuntimeDataWeek
	RuntimeDataMonth
)

func (r RuntimeDataType) GetSqlTime() string {
	switch r {
	case RuntimeDataHour:
		return "interval 1 hour"
	case RuntimeDataDay:
		return "interval 1 day"
	case RuntimeDataWeek:
		return "interval 1 week"
	case RuntimeDataMonth:
		return "interval 1 month"
	}
	return "interval 1 day"
}

func NewRuntimeLog(serviceName string, dateType RuntimeDataType) *RuntimeLog {
	return &RuntimeLog{
		serviceName:     serviceName,
		runtimeDataType: dateType,
	}
}

func (ac *RuntimeLog) SetItem(label string, value any, logLevelType enum.LogLevelType) {
	var v string
	t := reflect.TypeOf(value)
	switch t.Kind() {
	case reflect.Struct, reflect.Map, reflect.Slice:
		byteData, _ := json.Marshal(value)
		v = string(byteData)
	default:
		v = fmt.Sprintf("%v", value)
	}
	ac.itemList = append(ac.itemList, fmt.Sprintf("<div class=\"log_item %s\"><div class=\"log_item_label\">%s</div><div class=\"log_item_content\">%s</div></div>",
		logLevelType,
		label, v))
}

func (ac *RuntimeLog) SetItemInfo(label string, value any) {
	ac.SetItem(label, value, enum.LogInfoLevel)
}

func (ac *RuntimeLog) SetItemWarn(label string, value any) {
	ac.SetItem(label, value, enum.LogWarnLevel)
}

func (ac *RuntimeLog) SetItemError(label string, value any) {
	ac.SetItem(label, value, enum.LogErrorLevel)
}

func (ac *RuntimeLog) SetNowTime() {
	ac.itemList = append(ac.itemList, fmt.Sprintf("<div class=\"log_time\"></div>",
		time.Now().Format("2006-01-02 15:04:05")))
}

func (ac *RuntimeLog) SetError(label string, err error) {
	msg := e.WithStack(err)
	logrus.Errorf("%s %s", label, err.Error())
	ac.itemList = append(ac.itemList, fmt.Sprintf("<div class=\"log_error\"><div class=\"line\"><div class=\"label\">%s</div><div class=\"value\">%s</div><div class=\"type\">%T</div></div><div class=\"stack\">%+v</div></div>",
		label, err, err, msg))
}

func (ac *RuntimeLog) SetTitle(title string) {
	ac.title = title
}

// SetLevel设置操作日志级别 Info Warn Error
func (ac *RuntimeLog) SetLevel(level enum.LogLevelType) {
	ac.level = level
}

func (ac *RuntimeLog) SetLink(label string, href string) {
	ac.itemList = append(ac.itemList, fmt.Sprintf("<div class=\"log_item link\"><div class=\"log_item_label\">%s</div><div class=\"log_item_content\"><a href=\"%s\" target=\"_blank\">%s</a></div></div>",
		label, href, href))
}

func (ac *RuntimeLog) SetImage(src string) {
	ac.itemList = append(ac.itemList, fmt.Sprintf("<div class=\"log_image\"><img src=\"%s\" alt=\"\"></div>",
		src))
}
