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
	"github.com/chrisburnor/bespoke/internal/resolve"
)

// resolveFromCmd reads the --profile flag off cmd and the repo path off
// args[0], then calls resolve.Resolve. Used by every
// `bespoke agent <verb> <repo-path>` subcommand.
func resolveFromCmd(cmd *cobra.Command, args []string) (*resolve.Resolved, error) {
	home, err := config.Home()
	if err != nil {
		return nil, err
	}
	profile, _ := cmd.Flags().GetString("profile")
	return resolve.Resolve(resolve.Input{
		Home:     home,
		RepoPath: args[0],
		Profile:  profile,
	})
}

// composeInput is the data the compose-run builder needs. Kept flat and
// concrete so the builder is a pure function callable from tests.
type composeInput struct {
	DockerCmd      string
	RuntimeDir     string
	ComposeFile    string
	OverlayFiles   []string
	RepoPath       string
	HostUID        string
	HostGID        string
	CMD            string
	Privileged     bool
	AgentConfigDir string
	AgentConfigEnv string
}

// buildComposeRun returns the executable name, argv, and additional env
// vars needed to invoke `docker compose run --rm agent` against the
// resolved runtime. The runtime dir is targeted via --project-directory
// and -f so the docker child does not need its cwd changed — leaving the
// child's cwd alone keeps tools like kitty (which inherit new-panel cwd
// from the foreground process's /proc/<pid>/cwd) anchored to the user's
// invocation directory. When AgentConfigDir is set, a `--volume` flag is
// injected to bind-mount it at /agent inside the container, and
// BESPOKE_AGENT_CONFIG_ENV is forwarded so the entrypoint can export the
// agent-specific env var. Pure function — no filesystem or env access.
func buildComposeRun(in composeInput) (name string, args []string, env []string) {
	name = in.DockerCmd
	args = []string{
		"compose",
		"--project-directory", in.RuntimeDir,
		"-f", in.ComposeFile,
	}
	// Overlays appear after the base compose file. Compose treats later -f
	// files as overrides of earlier ones, so the harness's declaration order
	// becomes the precedence order.
	for _, overlay := range in.OverlayFiles {
		args = append(args, "-f", overlay)
	}
	args = append(args, "run", "--rm")
	if in.AgentConfigDir != "" {
		args = append(args, "--volume", in.AgentConfigDir+":/agent")
	}
	args = append(args, "agent")
	priv := "0"
	if in.Privileged {
		priv = "1"
	}
	env = []string{
		"BESPOKE_RUNTIME_DIR=" + in.RuntimeDir,
		"BESPOKE_REPO_PATH=" + in.RepoPath,
		"HOST_UID=" + in.HostUID,
		"HOST_GID=" + in.HostGID,
		"CMD=" + in.CMD,
		"BESPOKE_PRIVILEGED=" + priv,
		"BESPOKE_AGENT_CONFIG_ENV=" + in.AgentConfigEnv,
	}
	return
}

// composeInputFor turns a resolved profile/runtime plus the caller's repo
// path, CMD, and privileged flag into a composeInput. UID/GID fall back to
// the current OS user's values when the runtime's [host] section is blank.
func composeInputFor(g *config.Global, r *resolve.Resolved, repoPath, cmd string, privileged bool) (composeInput, error) {
	repoAbs, err := filepath.Abs(repoPath)
	if err != nil {
		return composeInput{}, fmt.Errorf("resolving repo path: %w", err)
	}
	runtimeAbs, err := filepath.Abs(r.RuntimePath)
	if err != nil {
		return composeInput{}, fmt.Errorf("resolving runtime path: %w", err)
	}
	uid, gid := r.Runtime.Host.UID, r.Runtime.Host.GID
	if uid == "" || gid == "" {
		u, err := user.Current()
		if err != nil {
			return composeInput{}, fmt.Errorf("looking up current user: %w", err)
		}
		if uid == "" {
			uid = u.Uid
		}
		if gid == "" {
			gid = u.Gid
		}
	}
	overlayFiles, err := resolveOverlayFiles(r, runtimeAbs)
	if err != nil {
		return composeInput{}, err
	}
	return composeInput{
		DockerCmd:      g.Docker.Cmd,
		RuntimeDir:     runtimeAbs,
		ComposeFile:    filepath.Join(runtimeAbs, r.Runtime.Compose.File),
		OverlayFiles:   overlayFiles,
		RepoPath:       repoAbs,
		HostUID:        uid,
		HostGID:        gid,
		CMD:            cmd,
		Privileged:     privileged,
		AgentConfigDir: r.Profile.Agent.AgentConfigDir,
		AgentConfigEnv: r.Profile.Agent.AgentConfigEnv,
	}, nil
}

// resolveOverlayFiles walks the profile's required overlay names, looks up
// each in the runtime's overlay map (resolve.Resolve has already verified
// every name is present), joins with runtimeAbs, and stats the result.
// Returns a hard error if any required overlay file is missing — at this
// point the harness has explicitly asked for it, so the load-time warning
// is no longer informational. Order matches the profile's declaration so
// compose precedence is predictable.
func resolveOverlayFiles(r *resolve.Resolved, runtimeAbs string) ([]string, error) {
	required := r.Profile.Overlays.Required
	if len(required) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(required))
	for _, name := range required {
		rel := r.Runtime.Compose.Overlays[name]
		full := filepath.Join(runtimeAbs, rel)
		if _, err := os.Stat(full); err != nil {
			return nil, fmt.Errorf("overlay %q (declared by runtime as %q) for profile %s: %w", name, rel, r.ProfilePath, err)
		}
		out = append(out, full)
	}
	return out, nil
}

// runAgent is the shared entry point for `agent run`, `agent shell`, and
// `agent bootstrap`. extractCMD pulls the per-subcommand CMD string out of
// the resolved profile; fieldName is the profile field name used in the
// "no CMD set" error message.
func runAgent(cmd *cobra.Command, args []string, extractCMD func(*config.Profile) string, fieldName string, privileged bool) error {
	home, err := config.Home()
	if err != nil {
		return err
	}
	g, _, err := config.LoadGlobal(home)
	if err != nil {
		return fmt.Errorf("loading global config: %w", err)
	}
	r, err := resolveFromCmd(cmd, args)
	if err != nil {
		return err
	}
	for _, w := range r.RuntimeWarnings {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: runtime %s: %s\n", r.RuntimePath, w)
	}
	cmdStr := extractCMD(r.Profile)
	if cmdStr == "" {
		return fmt.Errorf("resolved profile %s has empty %s", r.ProfilePath, fieldName)
	}
	in, err := composeInputFor(g, r, args[0], cmdStr, privileged)
	if err != nil {
		return err
	}
	return execComposeRun(in)
}

// execComposeRun actually invokes the docker subprocess. Split out from
// runAgent so tests can exercise the build path without docker.
func execComposeRun(in composeInput) error {
	name, args, extraEnv := buildComposeRun(in)
	if name == "" {
		return errors.New("docker.cmd is empty (no default applied?)")
	}
	c := exec.Command(name, args...)
	c.Env = append(os.Environ(), extraEnv...)
	c.Stdin = os.Stdin
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}
