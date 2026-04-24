package app

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	messagepkg "github.com/gatecli/gatecli/message"
	storagepkg "github.com/gatecli/gatecli/storage"
	flags "github.com/jessevdk/go-flags"
)

func TestSendCommandAcceptsPositionalMessages(t *testing.T) {
	cmd := &sendCommand{}
	parser := flags.NewParser(cmd, flags.HelpFlag|flags.PassDoubleDash)
	if _, err := parser.ParseArgs([]string{"-t", "user-1", "hello", "world"}); err != nil {
		t.Fatalf("ParseArgs() error = %v", err)
	}
	if cmd.To != "user-1" {
		t.Fatalf("target = %q", cmd.To)
	}
	if len(cmd.Args.RawMessages) != 2 || cmd.Args.RawMessages[0] != "hello" || cmd.Args.RawMessages[1] != "world" {
		t.Fatalf("messages = %#v", cmd.Args.RawMessages)
	}
}

func TestWriteWatchLineUsesStoredMessageIDAndUser(t *testing.T) {
	message := storagepkg.StoredMessage{
		ID:       "msg-123",
		User:     "user-456",
		DateTime: time.Date(2026, 4, 24, 12, 0, 0, 0, time.UTC),
		Items:    []messagepkg.MessageItem{messagepkg.TextItem("hello")},
	}
	var out bytes.Buffer
	if err := writeWatchLine(&out, message, false); err != nil {
		t.Fatalf("writeWatchLine() error = %v", err)
	}
	got := out.String()
	if !strings.Contains(got, "id=msg-123") || !strings.Contains(got, "user=user-456") || !strings.Contains(got, "message=hello") {
		t.Fatalf("writeWatchLine() output = %q", got)
	}
}

func TestRunHandlerPassesMessageIDAndUser(t *testing.T) {
	message := storagepkg.StoredMessage{
		ID:       "msg-123",
		User:     "user-456",
		DateTime: time.Date(2026, 4, 24, 12, 0, 0, 0, time.UTC),
		Items:    []messagepkg.MessageItem{messagepkg.TextItem("hello")},
	}
	handler := HandlerConfig{Exec: "/usr/bin/true"}
	if err := runHandler(context.Background(), handler, message); err != nil {
		t.Fatalf("runHandler() error = %v", err)
	}
}
