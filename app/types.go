package app

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"

	errorpkg "github.com/gatecli/gatecli/gerror"
	messagepkg "github.com/gatecli/gatecli/message"
	storagepkg "github.com/gatecli/gatecli/storage"
	flags "github.com/jessevdk/go-flags"
)

type HandlerConfig struct {
	Exec string   `json:"exec"`
	Args []string `json:"args,omitempty"`
}

type Config struct {
	SuperUser string                     `json:"superUser,omitempty"`
	DataDir   string                     `json:"dataDir,omitempty"`
	MediaTTL  time.Duration              `json:"mediaTTL,omitempty"`
	Executor  map[string][]HandlerConfig `json:"executor,omitempty"`
}

type configJSON struct {
	SuperUser string                     `json:"superUser,omitempty"`
	DataDir   string                     `json:"dataDir,omitempty"`
	MediaTTL  any                        `json:"mediaTTL,omitempty"`
	Executor  map[string][]HandlerConfig `json:"executor,omitempty"`
}

func (c Config) MarshalJSON() ([]byte, error) {
	payload := configJSON{
		SuperUser: c.SuperUser,
		DataDir:   c.DataDir,
		Executor:  c.Executor,
	}
	if c.MediaTTL != 0 {
		payload.MediaTTL = c.MediaTTL.String()
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, errorpkg.E(errorpkg.CodeInvalidConfig, "app.Config.MarshalJSON", "encode config JSON", err)
	}
	return data, nil
}

func (c *Config) UnmarshalJSON(data []byte) error {
	var payload configJSON
	if err := json.Unmarshal(data, &payload); err != nil {
		return errorpkg.E(errorpkg.CodeInvalidConfig, "app.Config.UnmarshalJSON", "decode config JSON", err)
	}
	c.SuperUser = payload.SuperUser
	c.DataDir = payload.DataDir
	c.Executor = payload.Executor
	c.MediaTTL = 0

	switch value := payload.MediaTTL.(type) {
	case nil:
		return nil
	case string:
		if strings.TrimSpace(value) == "" {
			return nil
		}
		duration, err := time.ParseDuration(value)
		if err != nil {
			return errorpkg.E(errorpkg.CodeInvalidConfig, "app.Config.UnmarshalJSON", "parse mediaTTL duration", err)
		}
		c.MediaTTL = duration
		return nil
	case float64:
		c.MediaTTL = time.Duration(value)
		return nil
	default:
		return errorpkg.E(errorpkg.CodeInvalidConfig, "app.Config.UnmarshalJSON", "invalid mediaTTL type", nil)
	}
}

type MessageEnvelope struct {
	ID       string
	DateTime time.Time
	User     string
	Items    []messagepkg.MessageItem
}

type WatchEvent struct {
	Message MessageEnvelope
}

type WatchOptions struct {
	User string
}

type SendRequest struct {
	User  string
	Items []messagepkg.MessageItem
}

type SendResult struct {
	MessageID string
}

type MediaCreateRequest struct {
	Metadata any
}

type MediaCreateResult struct {
	ID string
}

type Service interface {
	ServiceName() string
	SendMessage(ctx context.Context, req SendRequest) (SendResult, error)
	Watch(ctx context.Context, opts WatchOptions, handler func(context.Context, WatchEvent) error) error
}

type ConfigurableService interface {
	DefaultConfig() Config
}

type HookProvider interface {
	HookNames() []string
}

type CommandProvider interface {
	RegisterCommands(app *App, parser *flags.Parser) error
}

type MessageStore interface {
	StoreMessage(ctx context.Context, user string, items []messagepkg.MessageItem) (storagepkg.StoredMessage, error)
	GetMessageByID(ctx context.Context, id string) (storagepkg.StoredMessage, error)
	GetMessagesByUser(ctx context.Context, user string, limit int) ([]storagepkg.StoredMessage, error)
	ListMessages(ctx context.Context, user string, limit int) ([]storagepkg.StoredMessage, error)
}

type MediaStore interface {
	CreateMedia(ctx context.Context, metadata any) (storagepkg.StoredMedia, error)
	GetMediaByID(ctx context.Context, id string) (storagepkg.StoredMedia, error)
	MarkMediaDownloaded(ctx context.Context, id string, relativePath string) error
	ExpireMedia(ctx context.Context, ttl time.Duration) error
	MediaFilePath(id string) string
}

type App struct {
	service Service
	name    string
	config  Config
	paths   Paths
	storage *storagepkg.Storage
	parser  *flags.Parser
	stdout  io.Writer
	stderr  io.Writer
}

type Paths struct {
	HomeDir    string
	ConfigPath string
	RootDir    string
	DataDir    string
	DBPath     string
}

type sendCommand struct {
	app       *App
	To        string `short:"t" long:"target" description:"Target user ID"`
	ToAlias   string `long:"to" description:"Target user ID"`
	SuperUser bool   `short:"u" long:"su" description:"Use configured super user"`
	JSON      bool   `long:"json" description:"Parse message text as JSON"`
	Args      struct {
		RawMessages []string `positional-arg-name:"MSG" required:"true" description:"Message content"`
	} `positional-args:"yes"`
}

type watchCommand struct {
	app     *App
	Target  string `short:"t" long:"target" description:"Filter by user ID"`
	ToAlias string `long:"to" description:"Filter by user ID"`
	JSON    bool   `long:"json" description:"Output message as JSON"`
}

type daemonCommand struct {
	app       *App
	SuperUser string `long:"super-user" description:"Override configured super user"`
	DataDir   string `long:"data-dir" description:"Override data directory"`
	MediaTTL  string `long:"media-ttl" description:"Override media retention duration"`
	Executor  string `long:"executor" description:"Override executor config as a JSON object"`
}
