// service/ai_service/chat_stream.go
package ai_service

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"github.com/sirupsen/logrus"
)

type Choice struct {
	Index int `json:"index"`
	Delta struct {
		Content string `json:"content"`
	} `json:"delta"`
	Logprobs     interface{} `json:"logprobs"`
	FinishReason interface{} `json:"finish_reason"`
}

type StreamData struct {
	Id                string      `json:"id"`
	Choices           []Choice    `json:"choices"`
	Created           int         `json:"created"`
	Model             string      `json:"model"`
	Object            string      `json:"object"`
	SystemFingerprint interface{} `json:"system_fingerprint"`
}

//go:embed chat_stream.prompt
var chatStreamPrompt string

func ChatStream(content string, parms string) (msgChan chan string, err error) {
	msgChan = make(chan string)
	r := Request{
		Model: "gpt-3.5-turbo",
		Messages: []Message{
			{
				Role:    "system",
				Content: chatStreamPrompt + parms,
			},
			{
				Role:    "user",
				Content: content,
			},
		},
		Stream: true,
	}
	res, err := BaseRequest(r)
	if err != nil {
		return nil, err // 返回错误时需要关闭通道或返回nil
	}

	scanner := bufio.NewScanner(res.Body)
	scanner.Split(bufio.ScanLines)

	go func() {
		defer func() {
			close(msgChan) // 确保最终关闭通道
			res.Body.Close()
			if r := recover(); r != nil {
				logrus.Errorf("Recovered from panic: %v", r)
			}
		}()

		for scanner.Scan() {
			text := scanner.Text()
			if text == "" {
				continue
			}

			data := text[6:]
			if data == "[DONE]" {
				return
			}

			var item StreamData
			if err := json.Unmarshal([]byte(data), &item); err != nil {
				logrus.Errorf("解析失败 %v %s", err, data)
				continue
			}

			// 检查Choices是否有效
			if len(item.Choices) == 0 || item.Choices[0].Delta.Content == "" {
				continue
			}

			// 安全发送，防止通道已关闭
			select {
			case msgChan <- item.Choices[0].Delta.Content:
			default:
				logrus.Warn("Channel blocked, dropping message")
			}
		}

		if err := scanner.Err(); err != nil {
			logrus.Errorf("Scanner error: %v", err)
		}
	}()

	return msgChan, nil
}
