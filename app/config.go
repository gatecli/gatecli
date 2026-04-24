package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	errorpkg "github.com/gatecli/gatecli/gerror"
)

func loadConfig(configPath string, service Service) (Config, error) {
	cfg := Config{MediaTTL: 72 * time.Hour}
	if configurable, ok := service.(ConfigurableService); ok {
		cfg = mergeConfig(cfg, configurable.DefaultConfig())
	}

	configPath, err := expandPath(configPath)
	if err != nil {
		return Config{}, errorpkg.E(errorpkg.CodeIO, "app.loadConfig", "expand config path", err)
	}
	if err := os.MkdirAll(filepath.Dir(configPath), 0o755); err != nil {
		return Config{}, errorpkg.E(errorpkg.CodeIO, "app.loadConfig", "create config directory", err)
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if err := writeDefaultConfig(configPath, cfg); err != nil {
				return Config{}, err
			}
			return cfg, nil
		}
		return Config{}, errorpkg.E(errorpkg.CodeIO, "app.loadConfig", "read config file", err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return cfg, nil
	}
	var fileCfg Config
	if err := json.Unmarshal(data, &fileCfg); err != nil {
		return Config{}, errorpkg.E(errorpkg.CodeInvalidConfig, "app.loadConfig", "decode config file", err)
	}
	cfg = mergeConfig(cfg, fileCfg)
	return cfg, nil
}

func writeDefaultConfig(configPath string, cfg Config) error {
	if cfg.DataDir == "" {
		cfg.DataDir = filepath.Join(filepath.Dir(configPath), "data")
	}
	if cfg.MediaTTL == 0 {
		cfg.MediaTTL = 72 * time.Hour
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return errorpkg.E(errorpkg.CodeInvalidConfig, "app.writeDefaultConfig", "encode default config", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(configPath, data, 0o644); err != nil {
		return errorpkg.E(errorpkg.CodeIO, "app.writeDefaultConfig", "write default config", err)
	}
	return nil
}

func mergeConfig(base Config, override Config) Config {
	if override.SuperUser != "" {
		base.SuperUser = override.SuperUser
	}
	if override.DataDir != "" {
		base.DataDir = override.DataDir
	}
	if override.MediaTTL != 0 {
		base.MediaTTL = override.MediaTTL
	}
	if len(override.Executor) > 0 {
		base.Executor = override.Executor
	}
	return base
}
