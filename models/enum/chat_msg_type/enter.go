// models/enum/chat_msg_type/enter.go
package chat_msg_type

type MsgType = int8

const (
	TextMsgType MsgType = 1 + iota
	ImageMsgType
	MarkdownMsgType
	MsgReadType
)
