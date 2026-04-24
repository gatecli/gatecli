package app

import (
	"os"
	"path/filepath"
	"strings"

	errorpkg "github.com/gatecli/gatecli/gerror"
)

func defaultPaths(serviceName string) (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, errorpkg.E(errorpkg.CodeIO, "app.defaultPaths", "resolve home directory", err)
	}
	root := filepath.Join(home, ".gatecli", serviceName)
	configPath := filepath.Join(root, "config.json")
	dataDir := filepath.Join(root, "data")
	return Paths{
		HomeDir:    home,
		RootDir:    root,
		ConfigPath: configPath,
		DataDir:    dataDir,
		DBPath:     filepath.Join(root, "gatecli.db"),
	}, nil
}

func expandPath(path string) (string, error) {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", errorpkg.E(errorpkg.CodeIO, "app.expandPath", "resolve home directory", err)
		}
		path = filepath.Join(home, path[2:])
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", errorpkg.E(errorpkg.CodeIO, "app.expandPath", "resolve absolute path", err)
	}
	return abs, nil
}
