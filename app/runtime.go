package app

import (
	"context"
	"database/sql"
	"errors"
	"os"

	errorpkg "github.com/gatecli/gatecli/gerror"
	storagepkg "github.com/gatecli/gatecli/storage"
	flags "github.com/jessevdk/go-flags"
)

var errHelpRequested = &errorpkg.Error{Code: errorpkg.CodeInternal, Op: "app.buildParser", Message: "help requested"}

func (a *App) Run() error {
	return a.RunArgs(os.Args[1:])
}

func (a *App) RunArgs(args []string) error {
	defer a.storage.Close()
	if len(args) == 0 {
		a.parser.WriteHelp(a.stdout)
		return nil
	}
	_, err := a.parser.ParseArgs(args)
	if err == nil {
		return nil
	}
	if flags.WroteHelp(err) || errors.Is(err, errHelpRequested) {
		return nil
	}
	return errorpkg.E(errorpkg.CodeInternal, "app.RunArgs", "parse command arguments", err)
}

func (a *App) Close() error {
	return a.storage.Close()
}

func (a *App) Parser() *flags.Parser {
	return a.parser
}

func (a *App) Service() Service {
	return a.service
}

func (a *App) Storage() *storagepkg.Storage {
	return a.storage
}

func (a *App) DB() *sql.DB {
	return a.storage.DB()
}

func (a *App) Config() Config {
	return a.config
}

func (a *App) Paths() Paths {
	return a.paths
}

func (a *App) GetMessageFromID(ctx context.Context, id string) (storagepkg.StoredMessage, error) {
	return a.storage.GetMessageByID(ctx, id)
}

func (a *App) GetMessagesFromUser(ctx context.Context, user string, limit int) ([]storagepkg.StoredMessage, error) {
	return a.storage.GetMessagesByUser(ctx, user, limit)
}

func (a *App) ListMessages(ctx context.Context, user string, limit int) ([]storagepkg.StoredMessage, error) {
	return a.storage.ListMessages(ctx, user, limit)
}

func (a *App) GetMetadataFromID(ctx context.Context, id string) (storagepkg.StoredMedia, error) {
	return a.storage.GetMediaByID(ctx, id)
}

func (a *App) CreateMedia(ctx context.Context, metadata any) (storagepkg.StoredMedia, error) {
	return a.storage.CreateMedia(ctx, metadata)
}

func (a *App) MarkMediaDownloaded(ctx context.Context, id string, filePath string) error {
	return a.storage.MarkMediaDownloaded(ctx, id, filePath)
}

func (a *App) MediaFilePath(id string) string {
	return a.storage.MediaFilePath(id)
}

func (a *App) PrepareMediaFilePath(id string) (string, error) {
	return a.storage.PrepareMediaFilePath(id)
}

func (a *App) AddCommand(command string, shortDescription string, longDescription string, data interface{}) (*flags.Command, error) {
	return a.parser.AddCommand(command, shortDescription, longDescription, data)
}

func (a *App) buildParser() error {
	parser := flags.NewNamedParser(a.name, flags.HelpFlag|flags.PassDoubleDash)
	parser.Usage = "[command-options]"
	a.parser = parser

	send := &sendCommand{app: a}
	watch := &watchCommand{app: a}
	daemon := &daemonCommand{app: a}

	if _, err := parser.AddCommand("send", "send messages", "Send one or more messages to a target user.", send); err != nil {
		return errorpkg.E(errorpkg.CodeInternal, "app.buildParser", "register send command", err)
	}
	if _, err := parser.AddCommand("watch", "watch messages", "Stream incoming messages in text or JSON format.", watch); err != nil {
		return errorpkg.E(errorpkg.CodeInternal, "app.buildParser", "register watch command", err)
	}
	if _, err := parser.AddCommand("daemon", "run daemon", "Watch messages and forward them to configured executors.", daemon); err != nil {
		return errorpkg.E(errorpkg.CodeInternal, "app.buildParser", "register daemon command", err)
	}
	if provider, ok := a.service.(CommandProvider); ok {
		if err := provider.RegisterCommands(a, parser); err != nil {
			return errorpkg.E(errorpkg.CodeInternal, "app.buildParser", "register service commands", err)
		}
	}

	parser.CommandHandler = func(command flags.Commander, args []string) error {
		if command == nil {
			parser.WriteHelp(a.stdout)
			return errHelpRequested
		}
		return command.Execute(args)
	}

	return nil
}
