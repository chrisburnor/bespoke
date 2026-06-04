// Package scaffold implements the on-disk scaffolding logic used by
// `bespoke runtime new` and `bespoke profile new`. It ensures the global
// config and child directories exist, and writes new runtime / profile
// definitions from embedded templates.
package scaffold

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/chrisburnor/bespoke/internal/config"
	"github.com/chrisburnor/bespoke/internal/templates"
)

const (
	RuntimesDir       = "runtimes"
	ProfilesDir       = "profiles"
	embeddedConfigSrc = "data/" + config.Filename
)

// EnsureHome resolves $BESPOKE_HOME and creates the global config file,
// runtimes/ directory, and profiles/ directory if any are missing. It returns
// the resolved home path.
func EnsureHome() (string, error) {
	home, err := config.Home()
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
