package gatecli

import messagepkg "github.com/gatecli/gatecli/message"

type MessageItem = messagepkg.MessageItem

var (
	TextItem           = messagepkg.TextItem
	ParseMessage       = messagepkg.ParseMessage
	ParseMessageJSON   = messagepkg.ParseMessageJSON
	ParseMessageInput  = messagepkg.ParseMessageInput
	RenderMessage      = messagepkg.RenderMessage
	MarshalMessageJSON = messagepkg.MarshalMessageJSON
)
