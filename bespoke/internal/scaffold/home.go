// Package scaffold implements the on-disk scaffolding logic used by
// `bespoke runtime new` and `bespoke profile new`. It resolves $BESPOKE_HOME,
// ensures the global config and child directories exist, and writes new
// runtime / profile definitions from embedded templates.
package scaffold

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"bespoke/internal/config"
	"bespoke/internal/templates"
)

const (
	envBespokeHome    = "BESPOKE_HOME"
	defaultHomeRel    = ".config/bespoke"
	RuntimesDir       = "runtimes"
	ProfilesDir       = "profiles"
	embeddedConfigSrc = "data/" + config.Filename
)

// Home returns the resolved $BESPOKE_HOME directory, falling back to
// ~/.config/bespoke if the env var is unset.
func Home() (string, error) {
	if h := os.Getenv(envBespokeHome); h != "" {
		return h, nil
	}
	u, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(u, defaultHomeRel), nil
}

// EnsureHome resolves $BESPOKE_HOME and creates the global config file,
// runtimes/ directory, and profiles/ directory if any are missing. It returns
// the resolved home path.
func EnsureHome() (string, error) {
	home, err := Home()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Join(home, RuntimesDir), 0o755); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Join(home, ProfilesDir), 0o755); err != nil {
		return "", err
	}
	cfgPath := filepath.Join(home, config.Filename)
	if _, err := os.Stat(cfgPath); errors.Is(err, fs.ErrNotExist) {
		data, err := templates.FS.ReadFile(embeddedConfigSrc)
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(cfgPath, data, 0o644); err != nil {
			return "", err
		}
	} else if err != nil {
		return "", err
	}
	return home, nil
}
