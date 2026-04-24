package gatecli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConfigJSONSupportsDurationString(t *testing.T) {
	var cfg Config
	if err := json.Unmarshal([]byte(`{"mediaTTL":"72h","dataDir":"/tmp/data"}`), &cfg); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if cfg.MediaTTL != 72*time.Hour {
		t.Fatalf("MediaTTL = %v, want %v", cfg.MediaTTL, 72*time.Hour)
	}
	if cfg.DataDir != "/tmp/data" {
		t.Fatalf("DataDir = %q", cfg.DataDir)
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatalf("json.Unmarshal(marshaled) error = %v", err)
	}
	if payload["mediaTTL"] != "72h0m0s" {
		t.Fatalf("mediaTTL marshaled = %#v", payload["mediaTTL"])
	}
}

func TestConfigJSONInvalidMediaTTLTypeReturnsStructuredError(t *testing.T) {
	var cfg Config
	err := json.Unmarshal([]byte(`{"mediaTTL":{}}`), &cfg)
	if err == nil {
		t.Fatalf("expected error")
	}
	if !IsCode(err, CodeInvalidConfig) {
		t.Fatalf("expected invalid config error, got %v", err)
	}
}

func TestConfigJSONInvalidDurationReturnsStructuredError(t *testing.T) {
	var cfg Config
	err := json.Unmarshal([]byte(`{"mediaTTL":"not-a-duration"}`), &cfg)
	if err == nil {
		t.Fatalf("expected error")
	}
	if !IsCode(err, CodeInvalidConfig) {
		t.Fatalf("expected invalid config error, got %v", err)
	}
}

func TestParseMessageJSONInvalidTypeReturnsStructuredError(t *testing.T) {
	_, err := ParseMessageJSON(`[{"content":"hello"}]`)
	if err == nil {
		t.Fatalf("expected error")
	}
	if !IsCode(err, CodeInvalidMessage) && !IsCode(err, CodeParse) {
		t.Fatalf("expected invalid message or parse error, got %v", err)
	}
}

func TestParseMessageRoundTrip(t *testing.T) {
	input := "你好！[at?id=12345678]\n这是一张图片：\n[image?url=https%3A%2F%2Fexample.com%2Fa.jpg&format=jpg]"
	items, err := ParseMessage(input)
	if err != nil {
		t.Fatalf("ParseMessage() error = %v", err)
	}
	got := RenderMessage(items)
	want := "你好！[at?id=12345678]\n这是一张图片：\n[image?format=jpg&url=https%3A%2F%2Fexample.com%2Fa.jpg]"
	if got != want {
		t.Fatalf("RenderMessage() = %q, want %q", got, want)
	}
}

func TestParseMessageJSON(t *testing.T) {
	input := `[
		{"type":"text","content":"hello"},
		{"type":"at","id":"42"},
		{"type":"text","content":" world"}
	]`
	items, err := ParseMessageJSON(input)
	if err != nil {
		t.Fatalf("ParseMessageJSON() error = %v", err)
	}
	if got := RenderMessage(items); got != "hello[at?id=42] world" {
		t.Fatalf("RenderMessage() = %q", got)
	}
}

func TestRenderMessageSupportsResourceID(t *testing.T) {
	items := []MessageItem{{Type: "image", Fields: map[string]string{"resource_id": "media-123", "format": "jpg"}}}
	got := RenderMessage(items)
	want := "[image?format=jpg&resource_id=media-123]"
	if got != want {
		t.Fatalf("RenderMessage() = %q, want %q", got, want)
	}
}

func TestStorageStoreMessageRequiresUser(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := OpenStorage(filepath.Join(tempDir, "gatecli.db"), filepath.Join(tempDir, "data"))
	if err != nil {
		t.Fatalf("OpenStorage() error = %v", err)
	}
	defer storage.Close()

	_, err = storage.StoreMessage(context.Background(), "", []MessageItem{TextItem("hello")})
	if err == nil {
		t.Fatalf("expected error")
	}
	if !IsCode(err, CodeInvalidArgument) {
		t.Fatalf("expected invalid argument error, got %v", err)
	}
}

func TestStorageLifecycle(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := OpenStorage(filepath.Join(tempDir, "gatecli.db"), filepath.Join(tempDir, "data"))
	if err != nil {
		t.Fatalf("OpenStorage() error = %v", err)
	}
	defer storage.Close()

	ctx := context.Background()
	stored, err := storage.StoreMessage(ctx, "user-1", []MessageItem{TextItem("hello")})
	if err != nil {
		t.Fatalf("StoreMessage() error = %v", err)
	}
	loaded, err := storage.GetMessageByID(ctx, stored.ID)
	if err != nil {
		t.Fatalf("GetMessageByID() error = %v", err)
	}
	if loaded.User != "user-1" || RenderMessage(loaded.Items) != "hello" {
		t.Fatalf("loaded message = %+v", loaded)
	}

	media, err := storage.CreateMedia(ctx, map[string]any{"url": "https://example.com/a.jpg"})
	if err != nil {
		t.Fatalf("CreateMedia() error = %v", err)
	}
	path, err := storage.PrepareMediaFilePath(media.ID)
	if err != nil {
		t.Fatalf("PrepareMediaFilePath() error = %v", err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := storage.MarkMediaDownloaded(ctx, media.ID, path); err != nil {
		t.Fatalf("MarkMediaDownloaded() error = %v", err)
	}
	loadedMedia, err := storage.GetMediaByID(ctx, media.ID)
	if err != nil {
		t.Fatalf("GetMediaByID() error = %v", err)
	}
	if !loadedMedia.Downloaded || loadedMedia.FilePath != path {
		t.Fatalf("loaded media = %+v", loadedMedia)
	}
}

func TestExpireMediaDeletesFile(t *testing.T) {
	tempDir := t.TempDir()
	storage, err := OpenStorage(filepath.Join(tempDir, "gatecli.db"), filepath.Join(tempDir, "data"))
	if err != nil {
		t.Fatalf("OpenStorage() error = %v", err)
	}
	defer storage.Close()

	baseTime := time.Date(2026, 4, 24, 0, 0, 0, 0, time.UTC)
	storage.SetNowFunc(func() time.Time { return baseTime })

	ctx := context.Background()
	media, err := storage.CreateMedia(ctx, json.RawMessage(`{"kind":"image"}`))
	if err != nil {
		t.Fatalf("CreateMedia() error = %v", err)
	}
	path, err := storage.PrepareMediaFilePath(media.ID)
	if err != nil {
		t.Fatalf("PrepareMediaFilePath() error = %v", err)
	}
	if err := os.WriteFile(path, []byte("expired"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := storage.MarkMediaDownloaded(ctx, media.ID, path); err != nil {
		t.Fatalf("MarkMediaDownloaded() error = %v", err)
	}

	storage.SetNowFunc(func() time.Time { return baseTime.Add(96 * time.Hour) })
	if err := storage.ExpireMedia(ctx, 72*time.Hour); err != nil {
		t.Fatalf("ExpireMedia() error = %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected media file removed, stat err=%v", err)
	}
}

func TestCreateNilServiceReturnsStructuredError(t *testing.T) {
	_, err := Create(nil)
	if err == nil {
		t.Fatalf("expected error")
	}
	if !IsCode(err, CodeInvalidArgument) {
		t.Fatalf("expected invalid argument error, got %v", err)
	}
}

type testService struct{}

func (s *testService) ServiceName() string {
	return "gatecli-test-help"
}

func (s *testService) SendMessage(ctx context.Context, req SendRequest) (SendResult, error) {
	return SendResult{}, nil
}

func (s *testService) Watch(ctx context.Context, opts WatchOptions, handler func(context.Context, WatchEvent) error) error {
	return nil
}

func TestRunArgsWithoutCommandWritesHelp(t *testing.T) {
	originalStdout := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}
	os.Stdout = writer
	defer func() {
		os.Stdout = originalStdout
	}()

	app, err := Create(&testService{})
	if err != nil {
		_ = writer.Close()
		_ = reader.Close()
		t.Fatalf("Create() error = %v", err)
	}

	runErr := app.RunArgs(nil)
	if err := writer.Close(); err != nil {
		_ = reader.Close()
		t.Fatalf("writer.Close() error = %v", err)
	}
	data := make([]byte, 8192)
	n, err := reader.Read(data)
	_ = reader.Close()
	if err != nil && err.Error() != "EOF" {
		t.Fatalf("reader.Read() error = %v", err)
	}
	if runErr != nil {
		t.Fatalf("RunArgs(nil) error = %v", runErr)
	}
	output := string(data[:n])
	if !strings.Contains(output, "send") || !strings.Contains(output, "watch") || !strings.Contains(output, "daemon") {
		t.Fatalf("help output missing commands: %q", output)
	}
}

func TestStructuredErrorsSupportErrorsAs(t *testing.T) {
	_, err := Create(nil)
	if err == nil {
		t.Fatalf("expected error")
	}
	var structured *Error
	if !errors.As(err, &structured) {
		t.Fatalf("expected structured error, got %T", err)
	}
	if structured.Code != CodeInvalidArgument {
		t.Fatalf("code = %q", structured.Code)
	}
}
