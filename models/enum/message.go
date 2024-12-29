// models/enum/message.go
package enum

type MessageType int8

const (
	CommentMessageType MessageType = iota + 1
	ApplyMessageType
	DiggArticleMessageType
	UnDiggArticleMessageType
	DiggCommentMessageType
	UnDiggCommentMessageType
	CollectArticleMessageType
	UnCollectArticleMessageType
	SystemMessageType
)
