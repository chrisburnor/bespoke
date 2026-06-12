package config

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestHome_EnvVarWins(t *testing.T) {
	t.Setenv("BESPOKE_HOME", "/custom/path")
	got, err := Home()
	if err != nil {
		t.Fatalf("Home() error: %v", err)
	}
	if got != "/custom/path" {
		t.Errorf("Home() = %q, want %q", got, "/custom/path")
	}
}

func TestHome_DefaultsToUserConfigDir(t *testing.T) {
	t.Setenv("BESPOKE_HOME", "")
	t.Setenv("HOME", "/fake/home")
	got, err := Home()
	if err != nil {
		t.Fatalf("Home() error: %v", err)
	}
	want := filepath.Join("/fake/home", ".config", "bespoke")
	if got != want {
		t.Errorf("Home() = %q, want %q", got, want)
	}
}

func TestLoadGlobal_MissingFileReturnsDefaults(t *testing.T) {
	home := t.TempDir()
	g, unknown, err := LoadGlobal(home)
	if err != nil {
		t.Fatalf("LoadGlobal() error: %v", err)
	}
	if g == nil || !reflect.DeepEqual(*g, DefaultGlobal()) {
		t.Errorf("LoadGlobal() = %+v, want DefaultGlobal() %+v", g, DefaultGlobal())
	}
	if len(unknown) != 0 {
		t.Errorf("unknown = %v, want empty", unknown)
	}
}

func TestLoadGlobal_DefaultsPreservedWhenSectionAbsent(t *testing.T) {
	home := t.TempDir()
	// File present but with no [docker] section — Docker.Cmd should still default to "docker".
	writeFile(t, filepath.Join(home, Filename), "[defaults]\nruntime = \"web\"\n")
	g, _, err := LoadGlobal(home)
	if err != nil {
		t.Fatalf("LoadGlobal() error: %v", err)
	}
	if g.Docker.Cmd != "docker" {
		t.Errorf("Docker.Cmd = %q, want \"docker\" (default)", g.Docker.Cmd)
	}
}

func TestLoadGlobal_UserValueOverridesDefault(t *testing.T) {
	home := t.TempDir()
	writeFile(t, filepath.Join(home, Filename), "[docker]\ncmd = \"podman\"\n")
	g, _, err := LoadGlobal(home)
	if err != nil {
		t.Fatalf("LoadGlobal() error: %v", err)
	}
	if g.Docker.Cmd != "podman" {
		t.Errorf("Docker.Cmd = %q, want \"podman\"", g.Docker.Cmd)
	}
}

func TestLoadGlobal_ParsesKnownAndReportsUnknown(t *testing.T) {
	home := t.TempDir()
	writeFile(t, filepath.Join(home, Filename), `
[defaults]
runtime = "web"
profile = "claude"

[rate_limits]
pause_threshold = 0.9

[mystery]
foo = "bar"
`)
	g, unknown, err := LoadGlobal(home)
	if err != nil {
		t.Fatalf("LoadGlobal() error: %v", err)
	}
	if g.Defaults.Runtime != "web" || g.Defaults.Profile != "claude" {
		t.Errorf("defaults = %+v, want runtime=web profile=claude", g.Defaults)
	}
	if g.RateLimits.PauseThreshold != 0.9 {
		t.Errorf("pause_threshold = %v, want 0.9", g.RateLimits.PauseThreshold)
	}
	if !slices.Contains(unknown, "mystery.foo") {
		t.Errorf("unknown = %v, want to contain mystery.foo", unknown)
	}
}

func TestLoadRuntime_RoundTrip(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "runtimes", "web")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, RuntimeConfigFilename), `
[container]
base = "node:20-slim"

[users]
privileged_user = "root"
agent_user = "agent"

[host]
uid = "1000"
gid = "1000"

[extra]
note = "ignored"
`)
	rt, unknown, warnings, err := LoadRuntime(home, "web")
	if err != nil {
		t.Fatalf("LoadRuntime() error: %v", err)
	}
	if rt.Container.Base != "node:20-slim" {
		t.Errorf("container.base = %q, want node:20-slim", rt.Container.Base)
	}
	if rt.Users.AgentUser != "agent" {
		t.Errorf("users.agent_user = %q, want agent", rt.Users.AgentUser)
	}
	if rt.Host.UID != "1000" {
		t.Errorf("host.uid = %q, want 1000", rt.Host.UID)
	}
	if rt.Compose.File != "docker-compose.yml" {
		t.Errorf("compose.file = %q, want \"docker-compose.yml\" (default)", rt.Compose.File)
	}
	if !slices.Contains(unknown, "extra.note") {
		t.Errorf("unknown = %v, want to contain extra.note", unknown)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
}

func TestLoadRuntime_ComposeFileOverride(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "runtimes", "web")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, RuntimeConfigFilename), `
[compose]
file = "compose.yaml"
`)
	rt, _, _, err := LoadRuntime(home, "web")
	if err != nil {
		t.Fatalf("LoadRuntime() error: %v", err)
	}
	if rt.Compose.File != "compose.yaml" {
		t.Errorf("compose.file = %q, want \"compose.yaml\"", rt.Compose.File)
	}
}

func TestLoadRuntime_OverlayWarningsWhenFileMissing(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "runtimes", "web")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	// compose.ollama.yml is declared but not present on disk.
	// compose.gpu.yml is declared AND present — should not warn.
	if err := os.WriteFile(filepath.Join(dir, "compose.gpu.yml"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, RuntimeConfigFilename), `
[compose]
file = "docker-compose.yml"

[compose.overlays]
ollama = "compose.ollama.yml"
gpu = "compose.gpu.yml"
`)
	rt, _, warnings, err := LoadRuntime(home, "web")
	if err != nil {
		t.Fatalf("LoadRuntime() error: %v", err)
	}
	if rt.Compose.Overlays["ollama"] != "compose.ollama.yml" {
		t.Errorf("ollama overlay = %q, want compose.ollama.yml", rt.Compose.Overlays["ollama"])
	}
	if len(warnings) != 1 {
		t.Fatalf("warnings = %v, want exactly one (ollama)", warnings)
	}
	if !strings.Contains(warnings[0], "ollama") || !strings.Contains(warnings[0], "does not exist") {
		t.Errorf("warning = %q, want it to mention ollama and missing file", warnings[0])
	}
}

func TestLoadRuntime_OverlayDirectoryWarning(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "runtimes", "web")
	if err := os.MkdirAll(filepath.Join(dir, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, RuntimeConfigFilename), `
[compose.overlays]
bad = "subdir"
`)
	_, _, warnings, err := LoadRuntime(home, "web")
	if err != nil {
		t.Fatalf("LoadRuntime() error: %v", err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "directory") {
		t.Errorf("warnings = %v, want exactly one mentioning directory", warnings)
	}
}

func TestLoadProfile_RoundTrip(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, "profiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(home, "profiles", "claude.toml"), `
runtime = "web"

[agent]
agent_command = "claude"
shell_command = "bash"

[bootstrap]
path = "./bootstrap.sh"

[docs]
path = "./docs"
allowed_sources = ["docs.rs", "pkg.go.dev"]
`)
	p, unknown, err := LoadProfile(home, "claude")
	if err != nil {
		t.Fatalf("LoadProfile() error: %v", err)
	}
	if p.Runtime != "web" {
		t.Errorf("runtime = %q, want web", p.Runtime)
	}
	if p.Agent.AgentCommand != "claude" {
		t.Errorf("agent.agent_command = %q, want claude", p.Agent.AgentCommand)
	}
	wantSources := []string{"docs.rs", "pkg.go.dev"}
	if !reflect.DeepEqual(p.Docs.AllowedSources, wantSources) {
		t.Errorf("docs.allowed_sources = %v, want %v", p.Docs.AllowedSources, wantSources)
	}
	if len(unknown) != 0 {
		t.Errorf("unknown = %v, want empty", unknown)
	}
}

func TestLoadRuntime_ParseError(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "runtimes", "broken")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, RuntimeConfigFilename), "not = valid = toml [[[")
	if _, _, _, err := LoadRuntime(home, "broken"); err == nil {
		t.Fatal("LoadRuntime() of malformed file: want error, got nil")
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
