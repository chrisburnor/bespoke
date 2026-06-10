package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrisburnor/bespoke/internal/config"
)

const fixtureRuntime = `
[container]
base = "node:20-slim"
[users]
privileged_user = "root"
agent_user = "agent"
[host]
uid = ""
gid = ""
`

const fixtureProfile = `runtime = "web"
[agent]
agent_command = "claude"
shell_command = "bash"
[bootstrap]
path = "./bootstrap.sh"
[docs]
path = "./docs"
allowed_sources = []
`

func TestAgentResolve_PrintsBothPaths(t *testing.T) {
	home := t.TempDir()
	t.Setenv("BESPOKE_HOME", home)
	mustWrite(t, filepath.Join(home, "profiles", "claude.toml"), fixtureProfile)
	mustWrite(t, filepath.Join(home, "runtimes", "web", config.RuntimeConfigFilename), fixtureRuntime)

	stdout, _, err := runRoot(t, "agent", "resolve", "/tmp/some-repo", "--profile", "claude")
	if err != nil {
		t.Fatalf("agent resolve: unexpected error %v", err)
	}
	wantProfile := "profile: " + filepath.Join(home, "profiles", "claude.toml")
	wantRuntime := "runtime: " + filepath.Join(home, "runtimes", "web")
	if !strings.Contains(stdout, wantProfile) {
		t.Errorf("stdout missing %q\nstdout=%s", wantProfile, stdout)
	}
	if !strings.Contains(stdout, wantRuntime) {
		t.Errorf("stdout missing %q\nstdout=%s", wantRuntime, stdout)
	}
}

func TestAgentResolve_ErrorsWhenProfileMissing(t *testing.T) {
	home := t.TempDir()
	t.Setenv("BESPOKE_HOME", home)
	_, _, err := runRoot(t, "agent", "resolve", "/tmp/repo", "--profile", "ghost")
	if err == nil {
		t.Fatal("agent resolve with missing profile: want error, got nil")
	}
	if !strings.Contains(err.Error(), "\"ghost\"") {
		t.Errorf("error = %q, want it to mention the missing profile name", err)
	}
}

func mustWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
