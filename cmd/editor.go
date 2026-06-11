package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// resolveEditor returns the editor argv parsed from $VISUAL (preferred,
// per the Unix convention that VISUAL overrides EDITOR) falling back to
// $EDITOR. The caller appends the file path to the returned slice.
//
// Editor command parsing uses whitespace splitting, which handles the
// realistic 99% (`vim`, `code --wait`, `emacs -nw`). It does not handle
// shell quoting of paths containing spaces — users with such paths
// should set the env var to a wrapper script.
//
// Pure — takes a getenv function so tests can stub the environment.
func resolveEditor(getenv func(string) string) ([]string, error) {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		v := strings.TrimSpace(getenv(name))
		if v == "" {
			continue
		}
		parts := strings.Fields(v)
		if len(parts) == 0 {
			continue
		}
		return parts, nil
	}
	return nil, errors.New("no editor configured: set $EDITOR or $VISUAL")
}

// openInEditor resolves the editor from the environment and execs it
// against the given path, wired to the controlling terminal.
func openInEditor(path string) error {
	argv, err := resolveEditor(os.Getenv)
	if err != nil {
		return err
	}
	argv = append(argv, path)
	c := exec.Command(argv[0], argv[1:]...)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("editor exited with error: %w", err)
	}
	return nil
}
