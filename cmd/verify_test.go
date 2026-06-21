package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrisburnor/bespoke/internal/config"
)

// runRoot invokes the package's rootCmd in-process with the given args and
// returns captured stdout, stderr, and the cobra Execute() error. It resets
// the --silent-success flag afterwards because cobra retains flag values
// between invocations of the same Command instance.
func runRoot(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	out := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	rootCmd.SetOut(out)
	rootCmd.SetErr(errBuf)
	rootCmd.SetArgs(args)
	t.Cleanup(func() { _ = verifyCmd.Flags().Set("silent-success", "false") })
	err = rootCmd.Execute()
	return out.String(), errBuf.String(), err
}

// fixtureHome creates a temp dir, points BESPOKE_HOME at it for the test, and
// writes the given path -> body pairs as files (creating parent dirs).
func fixtureHome(t *testing.T, files map[string]string) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("BESPOKE_HOME", home)
	for rel, body := range files {
		path := filepath.Join(home, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return home
}

const goodRuntime = `
[container]
base = "node:20-slim"
[users]
privileged_user = "root"
agent_user = "agent"
[host]
uid = ""
gid = ""
`

const goodProfile = `
runtime = "web"
[agent]
agent_command = "claude"
shell_command = "bash"
[bootstrap]
path = "./bootstrap.sh"
[docs]
path = "./docs"
allowed_sources = ["docs.rs"]
`

func TestVerify_Clean(t *testing.T) {
	fixtureHome(t, map[string]string{
		config.Filename: "[defaults]\nruntime = \"web\"\n",
		"runtimes/web/" + config.RuntimeConfigFilename: goodRuntime,
		"profiles/claude.toml":                         goodProfile,
	})
	stdout, _, err := runRoot(t, "verify")
	if err != nil {
		t.Fatalf("verify on clean home: unexpected error %v", err)
	}
	if !strings.Contains(stdout, "all files verified") {
		t.Errorf("stdout = %q, want it to mention success", stdout)
	}
}

func TestVerify_SilentSuccessSuppressesOutput(t *testing.T) {
	fixtureHome(t, map[string]string{
		"runtimes/web/" + config.RuntimeConfigFilename: goodRuntime,
		"profiles/claude.toml":                         goodProfile,
	})
	stdout, stderr, err := runRoot(t, "verify", "--silent-success")
	if err != nil {
		t.Fatalf("verify --silent-success on clean home: unexpected error %v", err)
	}
	if stdout != "" || stderr != "" {
		t.Errorf("stdout=%q stderr=%q, want both empty", stdout, stderr)
	}
}

func TestVerify_ReportsParseErrorAndUnknownKey(t *testing.T) {
	home := fixtureHome(t, map[string]string{
		"runtimes/broken/" + config.RuntimeConfigFilename: "not = valid = toml [[[",
		"profiles/typo.toml":                              goodProfile + "\n[mystery]\nfoo = \"bar\"\n",
	})
	_, stderr, err := runRoot(t, "verify")
	if err == nil {
		t.Fatal("verify on broken home: want error, got nil")
	}
	wantContains := []string{
		filepath.Join(home, "runtimes", "broken"),
		filepath.Join(home, "profiles", "typo.toml"),
		"unknown key",
	}
	for _, want := range wantContains {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr missing %q\nstderr=%s", want, stderr)
		}
	}
}

func TestVerify_ReportsMissingOverlayFileAsProblem(t *testing.T) {
	runtimeWithMissing := goodRuntime + "\n[compose.overlays]\nollama = \"compose.ollama.yml\"\n"
	fixtureHome(t, map[string]string{
		"runtimes/web/" + config.RuntimeConfigFilename: runtimeWithMissing,
	})
	_, stderr, err := runRoot(t, "verify")
	if err == nil {
		t.Fatal("verify with missing overlay file: want error, got nil")
	}
	if !strings.Contains(stderr, "ollama") || !strings.Contains(stderr, "does not exist") {
		t.Errorf("stderr = %q, want it to mention ollama and missing file", stderr)
	}
}

func TestVerify_SilentSuccessStillReportsProblems(t *testing.T) {
	fixtureHome(t, map[string]string{
		"profiles/typo.toml": goodProfile + "\n[mystery]\nfoo = \"bar\"\n",
	})
	_, stderr, err := runRoot(t, "verify", "--silent-success")
	if err == nil {
		t.Fatal("verify --silent-success with problems: want error, got nil")
	}
	if !strings.Contains(stderr, "unknown key") {
		t.Errorf("stderr = %q, want to mention unknown key", stderr)
	}
}
