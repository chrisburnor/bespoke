package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/chrisburnor/bespoke/internal/config"
)

var runtimeBuildCmd = &cobra.Command{
	Use:   "build <name>",
	Short: "Build (or rebuild) the runtime's container image.",
	Long: "Runs `docker compose build agent` in $BESPOKE_HOME/runtimes/<name>/.\n" +
		"Use --no-cache to discard cached layers and rebuild from scratch.",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		noCache, _ := cmd.Flags().GetBool("no-cache")
		home, err := config.Home()
		if err != nil {
			return err
		}
		g, _, err := config.LoadGlobal(home)
		if err != nil {
			return fmt.Errorf("loading global config: %w", err)
		}
		runtimeDir := filepath.Join(home, "runtimes", args[0])
		if _, err := os.Stat(runtimeDir); err != nil {
			return fmt.Errorf("runtime %q: %w", args[0], err)
		}
		return execComposeBuild(g.Docker.Cmd, runtimeDir, noCache)
	},
}

// execComposeBuild runs `docker compose build [--no-cache] agent` in
// runtimeDir. The runtime's docker-compose.yml interpolates several
// `${VAR:?...}` env vars at parse time (CMD, ANTHROPIC_API_KEY,
// BESPOKE_RUNTIME_DIR, BESPOKE_REPO_PATH); build doesn't actually use them,
// but compose still demands they exist, so this fills in throwaway values
// for ones the host hasn't set.
func execComposeBuild(dockerCmd, runtimeDir string, noCache bool) error {
	if dockerCmd == "" {
		return errors.New("docker.cmd is empty (no default applied?)")
	}
	args := []string{"compose", "build"}
	if noCache {
		args = append(args, "--no-cache")
	}
	args = append(args, "agent")

	u, err := user.Current()
	if err != nil {
		return fmt.Errorf("looking up current user: %w", err)
	}

	c := exec.Command(dockerCmd, args...)
	c.Dir = runtimeDir
	c.Env = buildComposeBuildEnv(u.Uid, u.Gid, runtimeDir)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

// buildComposeBuildEnv returns the env for `docker compose build`. Host env
// wins for everything; placeholders fill in only the `${VAR:?}` keys that
// the default runtime's compose file requires at parse time.
func buildComposeBuildEnv(uid, gid, runtimeDir string) []string {
	required := map[string]string{
		"HOST_UID":            uid,
		"HOST_GID":            gid,
		"BESPOKE_RUNTIME_DIR": runtimeDir,
		"BESPOKE_REPO_PATH":   runtimeDir,
		"CMD":                 "true",
		"BESPOKE_PRIVILEGED":  "0",
		"ANTHROPIC_API_KEY":   "unused-during-build",
	}
	env := os.Environ()
	for k, v := range required {
		if os.Getenv(k) == "" {
			env = append(env, k+"="+v)
		}
	}
	return env
}

func init() {
	runtimeBuildCmd.Flags().Bool("no-cache", false, "discard cached layers and rebuild from scratch")
	runtimeCmd.AddCommand(runtimeBuildCmd)
}
