package app

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	errorpkg "github.com/gatecli/gatecli/gerror"
	storagepkg "github.com/gatecli/gatecli/storage"
)

func Create(service Service) (*App, error) {
	if service == nil {
		return nil, errorpkg.E(errorpkg.CodeInvalidArgument, "app.Create", "service is nil", nil)
	}
	name := strings.TrimSpace(service.ServiceName())
	if name == "" {
		return nil, errorpkg.E(errorpkg.CodeInvalidArgument, "app.Create", "service name is required", nil)
	}

	paths, err := defaultPaths(name)
	if err != nil {
		return nil, errorpkg.E(errorpkg.CodeIO, "app.Create", "resolve default paths", err)
	}

	cfg, err := loadConfig(paths.ConfigPath, service)
	if err != nil {
		return nil, errorpkg.E(errorpkg.CodeInvalidConfig, "app.Create", "load config", err)
	}
	if cfg.DataDir == "" {
		cfg.DataDir = paths.DataDir
	} else {
		cfg.DataDir, err = expandPath(cfg.DataDir)
		if err != nil {
			return nil, errorpkg.E(errorpkg.CodeIO, "app.Create", "expand data directory", err)
		}
	}
	if cfg.MediaTTL == 0 {
		cfg.MediaTTL = 72 * time.Hour
	}
	paths.DataDir = cfg.DataDir
	paths.RootDir = filepath.Dir(paths.ConfigPath)
	paths.DBPath = filepath.Join(paths.RootDir, "gatecli.db")

	storage, err := storagepkg.Open(paths.DBPath, paths.DataDir)
	if err != nil {
		return nil, errorpkg.E(errorpkg.CodeStorage, "app.Create", "open storage", err)
	}

	app := &App{
		service: service,
		name:    name,
		config:  cfg,
		paths:   paths,
		storage: storage,
		stdout:  os.Stdout,
		stderr:  os.Stderr,
	}

	if err := app.buildParser(); err != nil {
		_ = storage.Close()
		return nil, errorpkg.E(errorpkg.CodeInternal, "app.Create", "build parser", err)
	}
	return app, nil
}
