package storage

import (
	"encoding/json"
	"time"

	messagepkg "github.com/gatecli/gatecli/message"
)

type StoredMessage struct {
	ID       string
	DateTime time.Time
	User     string
	Items    []messagepkg.MessageItem
}

type StoredMedia struct {
	ID         string
	DateTime   time.Time
	Metadata   json.RawMessage
	Downloaded bool
	FilePath   string
}
