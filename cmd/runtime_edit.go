package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/chrisburnor/bespoke/internal/config"
)

var runtimeEditCmd = &cobra.Command{
	Use:   "edit <runtime-name> <file>",
	Short: "Open a file inside a runtime directory in $EDITOR.",
	Long: "Resolves $BESPOKE_HOME/runtimes/<runtime-name>/<file> and launches\n" +
		"the editor named by $VISUAL (preferred) or $EDITOR. <file> must be a\n" +
		"path inside the runtime directory; paths that escape via .. or symlinks\n" +
		"are rejected.",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		home, err := config.Home()
		if err != nil {
			return err
		}
		name, file := args[0], args[1]
		runtimeDir := filepath.Join(home, "runtimes", name)
		if info, err := os.Stat(runtimeDir); err != nil {
			return fmt.Errorf("runtime %q: %w", name, err)
		} else if !info.IsDir() {
			return fmt.Errorf("runtime %q: %s is not a directory", name, runtimeDir)
		}
		path, err := resolveRuntimeFile(runtimeDir, file)
		if err != nil {
			return err
		}
		return openInEditor(path)
	},
}

// resolveRuntimeFile joins runtimeDir with a user-supplied filename and
// rejects the result if it escapes runtimeDir via .. components or symlinks
// pointing outside, or if it does not resolve to a regular file. The
// returned path is the original (pre-symlink-eval) joined path so the user
// edits the file at the location they expect.
func resolveRuntimeFile(runtimeDir, file string) (string, error) {
	if filepath.IsAbs(file) {
		return "", fmt.Errorf("file %q: must be a path inside the runtime directory, not absolute", file)
	}
	runtimeAbs, err := filepath.Abs(runtimeDir)
	if err != nil {
		return "", fmt.Errorf("resolving runtime dir: %w", err)
	}
	joined := filepath.Join(runtimeAbs, file)
	rel, err := filepath.Rel(runtimeAbs, joined)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("file %q: escapes the runtime directory", file)
	}
	info, err := os.Lstat(joined)
	if err != nil {
		return "", fmt.Errorf("file %q: %w", file, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := filepath.EvalSymlinks(joined)
		if err != nil {
			return "", fmt.Errorf("file %q: resolving symlink: %w", file, err)
		}
		// EvalSymlinks resolves intermediate symlinks on the target side
		// (e.g., macOS /var -> /private/var); the runtime dir may sit
		// under such a chain too, so resolve it the same way before
		// comparing — otherwise legitimate in-runtime symlinks look
		// like escapes.
		runtimeReal, err := filepath.EvalSymlinks(runtimeAbs)
		if err != nil {
			return "", fmt.Errorf("resolving runtime dir: %w", err)
		}
		relTarget, err := filepath.Rel(runtimeReal, target)
		if err != nil || relTarget == ".." || strings.HasPrefix(relTarget, ".."+string(filepath.Separator)) {
			return "", fmt.Errorf("file %q: symlink target escapes the runtime directory", file)
		}
		info, err = os.Stat(target)
		if err != nil {
			return "", fmt.Errorf("file %q: %w", file, err)
		}
	}
	if info.IsDir() {
		return "", fmt.Errorf("file %q: is a directory", file)
	}
	return joined, nil
}

func init() {
	runtimeCmd.AddCommand(runtimeEditCmd)
}
