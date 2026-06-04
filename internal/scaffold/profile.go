package scaffold

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/chrisburnor/bespoke/internal/config"
	"github.com/chrisburnor/bespoke/internal/templates"
)

const (
	embeddedProfileTmpl = "data/profile.toml.tmpl"
	placeholder         = "FILL_ME_IN"
)

// defaultAgentConfigGitignore is dropped into the scaffolded agent-config
// directory. It excludes the directories and files Claude Code writes
// during normal use, so a user committing their profile to git doesn't end
// up tracking session transcripts, OAuth tokens, or local caches. Tune as
// other agents (Codex, Hermes) get their own scaffolding.
const defaultAgentConfigGitignore = `# Agent-written state that should not be checked in.
sessions/
projects/
shell-snapshots/
backups/
cache/
plugins/
statsig/
history.jsonl
*.json
!settings.json
`

// NewProfile scaffolds a new host-managed profile at
// $BESPOKE_HOME/profiles/<name>.toml from the embedded profile template,
// along with a sibling $BESPOKE_HOME/profiles/<name>-agent-config/ directory
// seeded with a .gitignore. The profile's `agent_config_dir` field is set
// to the absolute path of that directory; `runtime` is populated from
// [defaults].runtime in bespoke_config.toml if set, otherwise FILL_ME_IN.
// It errors if a profile of the same name already exists.
func NewProfile(name string) (string, error) {
	home, err := EnsureHome()
	if err != nil {
		return "", err
	}
	target := filepath.Join(home, ProfilesDir, name+".toml")
	if _, err := os.Stat(target); err == nil {
		return "", fmt.Errorf("profile %q already exists at %s", name, target)
	} else if !os.IsNotExist(err) {
		return "", err
	}
	agentConfigDir := filepath.Join(home, ProfilesDir, name+"-agent-config")
	if _, err := os.Stat(agentConfigDir); err == nil {
		return "", fmt.Errorf("agent-config dir for profile %q already exists at %s", name, agentConfigDir)
	} else if !os.IsNotExist(err) {
		return "", err
	}

	g, _, err := config.LoadGlobal(home)
	if err != nil {
		return "", err
	}
	runtime := g.Defaults.Runtime
	if runtime == "" {
		runtime = placeholder
	}
	tmplBytes, err := templates.FS.ReadFile(embeddedProfileTmpl)
	if err != nil {
		return "", err
	}
	tmpl, err := template.New("profile").Parse(string(tmplBytes))
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	data := struct {
		Runtime        string
		AgentConfigDir string
	}{Runtime: runtime, AgentConfigDir: agentConfigDir}
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}

	if err := os.MkdirAll(agentConfigDir, 0o755); err != nil {
		return "", fmt.Errorf("creating agent-config dir: %w", err)
	}
	gitignorePath := filepath.Join(agentConfigDir, ".gitignore")
	if err := os.WriteFile(gitignorePath, []byte(defaultAgentConfigGitignore), 0o644); err != nil {
		return "", fmt.Errorf("writing agent-config .gitignore: %w", err)
	}
	if err := os.WriteFile(target, buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	return target, nil
}
