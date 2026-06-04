package scaffold

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/chrisburnor/bespoke/internal/templates"
)

const embeddedRuntimeRoot = "data/runtime"

// NewRuntime scaffolds a new host-managed runtime at
// $BESPOKE_HOME/runtimes/<name>/ from the embedded runtime template tree. It
// returns the absolute path to the created directory. It errors if a runtime
// of the same name already exists.
func NewRuntime(name string) (string, error) {
	home, err := EnsureHome()
	if err != nil {
		return "", err
	}
	target := filepath.Join(home, RuntimesDir, name)
	if _, err := os.Stat(target); err == nil {
		return "", fmt.Errorf("runtime %q already exists at %s", name, target)
	} else if !os.IsNotExist(err) {
		return "", err
	}
	src, err := fs.Sub(templates.FS, embeddedRuntimeRoot)
	if err != nil {
		return "", err
	}
	if err := copyFS(src, target); err != nil {
		return "", err
	}
	return target, nil
}

// copyFS recursively copies all files in src into dst. Shell scripts (.sh)
// are written with mode 0755; everything else gets 0644.
func copyFS(src fs.FS, dst string) error {
	return fs.WalkDir(src, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dst, path)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(src, path)
		if err != nil {
			return err
		}
		mode := os.FileMode(0o644)
		if filepath.Ext(path) == ".sh" {
			mode = 0o755
		}
		return os.WriteFile(target, data, mode)
	})
}
