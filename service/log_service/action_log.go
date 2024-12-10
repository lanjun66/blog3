// service/log_service/action_service.go
package log_service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	e "github.com/pkg/errors"
	"github.com/sirupsen/logrus"
	"io"
	"net/http"
	"reflect"
	"server/core"
	"server/global"
	"server/models"
	"server/models/enum"
	"server/utils/jwts"
	"strings"
)

type ActionLog struct {
	c                  *gin.Context
	level              enum.LogLevelType
	title              string
	requestBody        []byte
	responseBody       []byte
	log                *models.Log
	showRequest        bool
	showResponse       bool
	showResponseHeader bool
	showRequestHeader  bool
	itemList           []string
	responseHeader     http.Header
	isMiddleWare       bool
}

func NewActionLog(c *gin.Context) *ActionLog {
	return &ActionLog{
		c: c,
	}
}

// GetLog 从 gin.Context 中获取当前请求的 ActionLog 对象。
// 如果该日志对象不存在或类型不正确，它会创建一个新的 ActionLog 实例。
func GetLog(c *gin.Context) *ActionLog {
	_log, ok := c.Get("log")
	if !ok {
		// 如果上下文中没有找到 "log" 键，返回一个新的 ActionLog
		return NewActionLog(c)
	}
	// 如果找到了 "log" 键，尝试将其类型断言为 *ActionLog
	log, ok := _log.(*ActionLog)
	if !ok { // 如果类型断言失败，说明类型不匹配，返回一个新的 ActionLog
		return NewActionLog(c)
	}
	c.Set("saveLog", true)
	return log
}

func (ac *ActionLog) SetRequest(c *gin.Context) {
	byteData, err := io.ReadAll(c.Request.Body)
	if err != nil {
		logrus.Errorf(err.Error())
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(byteData))
	ac.requestBody = byteData
}

func (ac *ActionLog) SetResponse(data []byte) {
	ac.responseBody = data
}

func (ac *ActionLog) ShowRequest() {
	ac.showRequest = true
}

func (ac *ActionLog) ShowResponse() {
	ac.showResponse = true
}

func (ac *ActionLog) ShowResponseHeader() {
	ac.showResponseHeader = true
}

func (ac *ActionLog) ShowRequestHeader() {
	ac.showRequestHeader = true
}

// SetTitle设置操作日志标题
func (ac *ActionLog) SetTitle(title string) {
	ac.title = title
}

func (ac *ActionLog) SetLink(label string, href string) {
	ac.itemList = append(ac.itemList, fmt.Sprintf("<div class=\"log_item link\"><div class=\"log_item_label\">%s</div><div class=\"log_item_content\"><a href=\"%s\" target=\"_blank\">%s</a></div></div>",
		label, href, href))
}

func (ac *ActionLog) SetImage(src string) {
	ac.itemList = append(ac.itemList, fmt.Sprintf("<div class=\"log_image\"><img src=\"%s\" alt=\"\"></div>",
		src))
}

// SetLevel设置操作日志级别 Info Warn Error
func (ac *ActionLog) SetLevel(level enum.LogLevelType) {
	ac.level = level
}

func (ac *ActionLog) SetItem(label string, value any, logLevelType enum.LogLevelType) {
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

func (ac *ActionLog) SetItemInfo(label string, value any) {
	ac.SetItem(label, value, enum.LogInfoLevel)
}

func (ac *ActionLog) SetItemWarn(label string, value any) {
	ac.SetItem(label, value, enum.LogWarnLevel)
}

func (ac *ActionLog) SetItemError(label string, value any) {
	ac.SetItem(label, value, enum.LogErrorLevel)
}

func (ac *ActionLog) SetResponseHeader(header http.Header) {
	ac.responseHeader = header
}

func (ac *ActionLog) SetError(label string, err error) {
	msg := e.WithStack(err)
	logrus.Errorf("%s %s", label, err.Error())
	ac.itemList = append(ac.itemList, fmt.Sprintf("<div class=\"log_error\"><div class=\"line\"><div class=\"label\">%s</div><div class=\"value\">%s</div><div class=\"type\">%T</div></div><div class=\"stack\">%+v</div></div>",
		label, err, err, msg))
}

func (ac *ActionLog) MiddleWareSave() {
	_saveLog, _ := ac.c.Get("saveLog")
	saveLog, _ := _saveLog.(bool)
	if !saveLog {
		return
	}
	if ac.log == nil {
		// 创建
		ac.isMiddleWare = true
		ac.Save()
		return
	}
	// 在视图更新
	// 响应头
	if ac.showResponseHeader {
		byteData, _ := json.Marshal(ac.responseHeader)
		ac.itemList = append(ac.itemList, fmt.Sprintf("<div class=\"log_response_header\"><pre class=\"log_json_body\">%s</pre></div>", string(byteData)))
	}
	// 设置响应
	if ac.showResponse {
		ac.itemList = append(ac.itemList, fmt.Sprintf("<div class=\"log_response\"><pre class=\"log_json_body\">%s</pre></div>", string(ac.responseBody)))
	}

	ac.Save()
}

// Save 保存用户操作日志
// 1.Save只能在日志响应中间件调用
// 2.在视图调用Save，返回日志id，
func (ac *ActionLog) Save() (id uint) {
	if ac.log != nil { // 如果之前save过，就是更新ActionLog
		newContent := strings.Join(ac.itemList, "\n")
		content := ac.log.Content + "\n" + newContent
		global.DB.Model(ac.log).Updates(map[string]interface{}{
			"content": content,
		})
		ac.itemList = []string{}
		return ac.log.ID
	}
	var newItemList []string
	// 请求头
	if ac.showRequestHeader {
		byteData, _ := json.Marshal(ac.c.Request.Header)
		newItemList = append(newItemList, fmt.Sprintf("<div class=\"log_request_header\"><pre class=\"log_json_body\">%s</pre></div>", string(byteData)))
	}
	// 设置请求
	if ac.showRequest {
		newItemList = append(newItemList, fmt.Sprintf("<div class=\"log_request\"><div class=\"log_request_head\"><span class=\"log_request_method%s\">%s</span><span class=\"log_request_path\">%s</span></div><div class=\"log_request_body\"><pre class=\"log_json_body\">%s</pre></div></div>",
			strings.ToLower(ac.c.Request.Method),
			ac.c.Request.Method,
			ac.c.Request.URL.Path,
			string(ac.requestBody),
		))
	}
	// 中间content
	newItemList = append(newItemList, ac.itemList...)

	if ac.isMiddleWare {
		// 响应头
		if ac.showResponseHeader {
			byteData, _ := json.Marshal(ac.responseHeader)
			newItemList = append(newItemList, fmt.Sprintf("<div class=\"log_response_header\"><pre class=\"log_json_body\">%s</pre></div>", string(byteData)))
		}
		// 设置响应
		if ac.showResponse {
			newItemList = append(newItemList, fmt.Sprintf("<div class=\"log_response\"><pre class=\"log_json_body\">%s</pre></div>", string(ac.responseBody)))
		}
	}
	ip := ac.c.ClientIP()
	addr := core.GetIpAddr(ip)
	userID := uint(0)
	claims, err := jwts.ParseTokenByGin(ac.c)
	if err == nil && claims != nil {
		userID = claims.UserID
	}
	log := models.Log{
		LogType: enum.ActionLogType,
		Title:   ac.title,
		Content: strings.Join(newItemList, "\n"),
		Level:   ac.level,
		UserID:  userID,
		IP:      ip,
		Addr:    addr,
	}
	err = global.DB.Create(&log).Error
	if err != nil {
		logrus.Errorf("日志创建失败 %v", err)
		return
	}
	// 备份日志
	ac.log = &log
	ac.itemList = []string{}
	return log.ID
}
