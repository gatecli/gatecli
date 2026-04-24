package app

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	errorpkg "github.com/gatecli/gatecli/gerror"
	messagepkg "github.com/gatecli/gatecli/message"
	storagepkg "github.com/gatecli/gatecli/storage"
)

func (c *sendCommand) Execute(args []string) error {
	if len(args) > 0 {
		return errorpkg.E(errorpkg.CodeInvalidArgument, "app.send.Execute", fmt.Sprintf("unexpected arguments: %v", args), nil)
	}
	ctx := context.Background()
	target := c.targetUser()
	if target == "" {
		return errorpkg.E(errorpkg.CodeInvalidArgument, "app.send.Execute", "target user is required", nil)
	}

	for _, raw := range c.RawMessages {
		items, err := messagepkg.ParseMessageInput(raw, c.JSON)
		if err != nil {
			return errorpkg.E(errorpkg.CodeInvalidMessage, "app.send.Execute", "parse message", err)
		}
		_, err = c.app.service.SendMessage(ctx, SendRequest{User: target, Items: items})
		if err != nil {
			return errorpkg.E(errorpkg.CodeInternal, "app.send.Execute", "send message", err)
		}
		stored, err := c.app.storage.StoreMessage(ctx, target, items)
		if err != nil {
			return errorpkg.E(errorpkg.CodeStorage, "app.send.Execute", "store sent message", err)
		}
		fmt.Fprintf(c.app.stdout, "%s\n", stored.ID)
	}
	return nil
}

func (c *sendCommand) targetUser() string {
	if c.To != "" {
		return c.To
	}
	if c.ToAlias != "" {
		return c.ToAlias
	}
	if c.SuperUser {
		return c.app.config.SuperUser
	}
	return ""
}

func (c *watchCommand) Execute(args []string) error {
	if len(args) > 0 {
		return errorpkg.E(errorpkg.CodeInvalidArgument, "app.watch.Execute", fmt.Sprintf("unexpected arguments: %v", args), nil)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	user := c.Target
	if user == "" {
		user = c.ToAlias
	}
	return c.app.service.Watch(ctx, WatchOptions{User: user}, func(ctx context.Context, event WatchEvent) error {
		stored, err := c.app.storage.StoreMessage(ctx, event.Message.User, event.Message.Items)
		if err != nil {
			return errorpkg.E(errorpkg.CodeStorage, "app.watch.Execute", "store watched message", err)
		}
		stored.ID = firstNonEmpty(event.Message.ID, stored.ID)
		stored.DateTime = chooseTime(event.Message.DateTime, stored.DateTime)
		if err := writeWatchLine(c.app.stdout, stored, c.JSON); err != nil {
			return errorpkg.E(errorpkg.CodeIO, "app.watch.Execute", "write watch output", err)
		}
		return nil
	})
}

func (c *daemonCommand) Execute(args []string) error {
	if len(args) > 0 {
		return errorpkg.E(errorpkg.CodeInvalidArgument, "app.daemon.Execute", fmt.Sprintf("unexpected arguments: %v", args), nil)
	}

	cfg := c.app.config
	if err := applyConfigOverrides(&cfg, c); err != nil {
		return err
	}
	if err := c.app.storage.ExpireMedia(context.Background(), cfg.MediaTTL); err != nil {
		return errorpkg.E(errorpkg.CodeStorage, "app.daemon.Execute", "expire media", err)
	}

	hooks := cfg.Executor
	if len(hooks) == 0 {
		return errorpkg.E(errorpkg.CodeInvalidConfig, "app.daemon.Execute", "no executor configured", nil)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return c.app.service.Watch(ctx, WatchOptions{}, func(ctx context.Context, event WatchEvent) error {
		stored, err := c.app.storage.StoreMessage(ctx, event.Message.User, event.Message.Items)
		if err != nil {
			return errorpkg.E(errorpkg.CodeStorage, "app.daemon.Execute", "store daemon message", err)
		}
		stored.ID = firstNonEmpty(event.Message.ID, stored.ID)
		stored.DateTime = chooseTime(event.Message.DateTime, stored.DateTime)
		if err := writeWatchLine(c.app.stdout, stored, false); err != nil {
			return errorpkg.E(errorpkg.CodeIO, "app.daemon.Execute", "write daemon output", err)
		}

		targetHooks := selectHooks(c.app.service, hooks)
		for _, handler := range targetHooks {
			if err := runHandler(ctx, handler, stored); err != nil {
				return err
			}
		}
		return nil
	})
}

func writeWatchLine(w io.Writer, message storagepkg.StoredMessage, jsonMode bool) error {
	if jsonMode {
		payload := map[string]any{
			"time":    message.DateTime.Format(time.RFC3339Nano),
			"id":      message.User,
			"message": message.Items,
		}
		data, err := json.Marshal(payload)
		if err != nil {
			return errorpkg.E(errorpkg.CodeParse, "app.writeWatchLine", "encode watch payload", err)
		}
		_, err = fmt.Fprintf(w, "%s\n", data)
		if err != nil {
			return errorpkg.E(errorpkg.CodeIO, "app.writeWatchLine", "write watch payload", err)
		}
		return nil
	}
	_, err := fmt.Fprintf(w, "[%s] id=%s message=%s\n", message.DateTime.Format(time.RFC3339Nano), message.User, messagepkg.RenderMessage(message.Items))
	if err != nil {
		return errorpkg.E(errorpkg.CodeIO, "app.writeWatchLine", "write watch line", err)
	}
	return nil
}

func runHandler(ctx context.Context, handler HandlerConfig, message storagepkg.StoredMessage) error {
	if strings.TrimSpace(handler.Exec) == "" {
		return errorpkg.E(errorpkg.CodeInvalidConfig, "app.runHandler", "executor exec is required", nil)
	}
	args := append([]string{}, handler.Args...)
	args = append(args,
		"--time", message.DateTime.Format(time.RFC3339Nano),
		"--id", message.User,
		"--message", messagepkg.RenderMessage(message.Items),
	)
	if data, err := messagepkg.MarshalMessageJSON(message.Items); err == nil {
		args = append(args, "--json", string(data))
	}
	cmd := exec.CommandContext(ctx, handler.Exec, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return errorpkg.E(errorpkg.CodeInternal, "app.runHandler", "run executor", err)
	}
	return nil
}

func selectHooks(service Service, hooks map[string][]HandlerConfig) []HandlerConfig {
	if len(hooks) == 0 {
		return nil
	}
	if provider, ok := service.(HookProvider); ok {
		for _, name := range provider.HookNames() {
			if handlers, ok := hooks[name]; ok {
				return handlers
			}
		}
	}
	if handlers, ok := hooks["handlers"]; ok {
		return handlers
	}
	if handlers, ok := hooks["hooks"]; ok {
		return handlers
	}
	for _, handlers := range hooks {
		return handlers
	}
	return nil
}

func applyConfigOverrides(cfg *Config, command *daemonCommand) error {
	if strings.TrimSpace(command.SuperUser) != "" {
		cfg.SuperUser = command.SuperUser
	}
	if strings.TrimSpace(command.DataDir) != "" {
		path, err := expandPath(command.DataDir)
		if err != nil {
			return errorpkg.E(errorpkg.CodeIO, "app.applyConfigOverrides", "expand data directory", err)
		}
		cfg.DataDir = path
	}
	if strings.TrimSpace(command.MediaTTL) != "" {
		duration, err := time.ParseDuration(command.MediaTTL)
		if err != nil {
			return errorpkg.E(errorpkg.CodeInvalidConfig, "app.applyConfigOverrides", "parse media TTL", err)
		}
		cfg.MediaTTL = duration
	}
	if strings.TrimSpace(command.Executor) != "" {
		var executor map[string][]HandlerConfig
		if err := json.Unmarshal([]byte(command.Executor), &executor); err != nil {
			return errorpkg.E(errorpkg.CodeInvalidConfig, "app.applyConfigOverrides", "parse executor override", err)
		}
		cfg.Executor = executor
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func chooseTime(values ...time.Time) time.Time {
	for _, value := range values {
		if !value.IsZero() {
			return value
		}
	}
	return time.Time{}
}
