// Package config defines the schema types for Bespoke's global configuration
// and provides helpers for loading them from $BESPOKE_HOME.
package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Filename is the name of the global Bespoke configuration file inside
// $BESPOKE_HOME.
const Filename = "bespoke_config.toml"

const (
	envBespokeHome = "BESPOKE_HOME"
	defaultHomeRel = ".config/bespoke"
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

// Global is the schema for $BESPOKE_HOME/bespoke_config.toml.
type Global struct {
	Defaults   Defaults   `mapstructure:"defaults"`
	RateLimits RateLimits `mapstructure:"rate_limits"`
}

type Defaults struct {
	Runtime      string `mapstructure:"runtime"`
	RuntimeImage string `mapstructure:"runtime_image"`
	Profile      string `mapstructure:"profile"`
}

type RateLimits struct {
	PauseThreshold float64 `mapstructure:"pause_threshold"`
}

// LoadGlobal reads $BESPOKE_HOME/bespoke_config.toml. If the file does not
// exist, it returns a zero-valued Global with no error — callers decide whether
// that is fatal in their context.
func LoadGlobal(home string) (*Global, error) {
	path := filepath.Join(home, Filename)
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return &Global{}, nil
	} else if err != nil {
		return nil, err
	}
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("toml")
	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}
	var g Global
	if err := v.Unmarshal(&g); err != nil {
		return nil, err
	}
	return &g, nil
}
