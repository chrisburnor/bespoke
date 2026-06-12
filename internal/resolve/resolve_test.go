package resolve_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chrisburnor/bespoke/internal/config"
	"github.com/chrisburnor/bespoke/internal/resolve"
)

const minimalRuntime = `
[container]
base = "node:20-slim"
[users]
privileged_user = "root"
agent_user = "agent"
[host]
uid = ""
gid = ""
`

// setupHome creates a temp $BESPOKE_HOME and writes the given files (paths
// relative to home) creating parent dirs as needed. Returns the home path.
func setupHome(t *testing.T, files map[string]string) string {
	t.Helper()
	home := t.TempDir()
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

func profileWithRuntime(name string) string {
	return "runtime = \"" + name + "\"\n[agent]\nagent_command = \"claude\"\nshell_command = \"bash\"\n[bootstrap]\npath = \"./bootstrap.sh\"\n[docs]\npath = \"./docs\"\nallowed_sources = []\n"
}

func TestResolve_ProfileFlagAsPath(t *testing.T) {
	home := setupHome(t, map[string]string{
		"runtimes/web/" + config.RuntimeConfigFilename: minimalRuntime,
	})
	external := filepath.Join(t.TempDir(), "ci-profile.toml")
	if err := os.WriteFile(external, []byte(profileWithRuntime("web")), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := resolve.Resolve(resolve.Input{Home: home, Profile: external})
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if r.ProfilePath != external {
		t.Errorf("ProfilePath = %q, want %q", r.ProfilePath, external)
	}
	wantRuntime := filepath.Join(home, "runtimes", "web")
	if r.RuntimePath != wantRuntime {
		t.Errorf("RuntimePath = %q, want %q", r.RuntimePath, wantRuntime)
	}
}

func TestResolve_ProfileFlagAsName(t *testing.T) {
	home := setupHome(t, map[string]string{
		"profiles/claude.toml":                         profileWithRuntime("web"),
		"runtimes/web/" + config.RuntimeConfigFilename: minimalRuntime,
	})
	r, err := resolve.Resolve(resolve.Input{Home: home, Profile: "claude"})
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if r.ProfilePath != filepath.Join(home, "profiles", "claude.toml") {
		t.Errorf("ProfilePath = %q", r.ProfilePath)
	}
	if r.Profile.Runtime != "web" {
		t.Errorf("Profile.Runtime = %q, want web", r.Profile.Runtime)
	}
}

func TestResolve_FallsBackToGlobalDefaultProfile(t *testing.T) {
	home := setupHome(t, map[string]string{
		config.Filename: "[defaults]\nprofile = \"claude\"\n",
		"profiles/claude.toml":                         profileWithRuntime("web"),
		"runtimes/web/" + config.RuntimeConfigFilename: minimalRuntime,
	})
	r, err := resolve.Resolve(resolve.Input{Home: home})
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if r.ProfilePath != filepath.Join(home, "profiles", "claude.toml") {
		t.Errorf("ProfilePath = %q", r.ProfilePath)
	}
}

func TestResolve_RuntimeFallsBackToGlobalDefault(t *testing.T) {
	// Profile has empty `runtime`; [defaults].runtime should be used.
	emptyRuntimeProfile := "runtime = \"\"\n[agent]\nagent_command=\"claude\"\nshell_command=\"bash\"\n"
	home := setupHome(t, map[string]string{
		config.Filename:                                  "[defaults]\nruntime = \"web\"\n",
		"profiles/claude.toml":                           emptyRuntimeProfile,
		"runtimes/web/" + config.RuntimeConfigFilename: minimalRuntime,
	})
	r, err := resolve.Resolve(resolve.Input{Home: home, Profile: "claude"})
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if r.Profile.Runtime != "web" {
		t.Errorf("Profile.Runtime after merge = %q, want web", r.Profile.Runtime)
	}
}

func TestResolve_ProfileRuntimeOverridesGlobalDefault(t *testing.T) {
	home := setupHome(t, map[string]string{
		config.Filename:                                "[defaults]\nruntime = \"other\"\n",
		"profiles/claude.toml":                         profileWithRuntime("web"),
		"runtimes/web/" + config.RuntimeConfigFilename: minimalRuntime,
		"runtimes/other/" + config.RuntimeConfigFilename: minimalRuntime,
	})
	r, err := resolve.Resolve(resolve.Input{Home: home, Profile: "claude"})
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if r.RuntimePath != filepath.Join(home, "runtimes", "web") {
		t.Errorf("RuntimePath = %q, want runtimes/web", r.RuntimePath)
	}
}

func TestResolve_ErrorNoProfileSelected(t *testing.T) {
	home := setupHome(t, nil)
	_, err := resolve.Resolve(resolve.Input{Home: home})
	if err == nil {
		t.Fatal("Resolve with no flags + no global default: want error, got nil")
	}
	if !strings.Contains(err.Error(), "no profile selected") {
		t.Errorf("error = %q, want it to say \"no profile selected\"", err)
	}
}

func TestResolve_ErrorProfilePathMissing(t *testing.T) {
	home := setupHome(t, nil)
	_, err := resolve.Resolve(resolve.Input{Home: home, Profile: "/does/not/exist.toml"})
	if err == nil {
		t.Fatal("Resolve with missing --profile path: want error, got nil")
	}
	if !strings.Contains(err.Error(), "--profile") {
		t.Errorf("error = %q, want it to mention --profile", err)
	}
}

func TestResolve_ErrorNamedProfileMissing(t *testing.T) {
	home := setupHome(t, nil)
	_, err := resolve.Resolve(resolve.Input{Home: home, Profile: "nope"})
	if err == nil {
		t.Fatal("Resolve with missing named profile: want error, got nil")
	}
	if !strings.Contains(err.Error(), "\"nope\"") {
		t.Errorf("error = %q, want it to quote the profile name", err)
	}
}

func TestResolve_ErrorRuntimeMissing(t *testing.T) {
	home := setupHome(t, map[string]string{
		"profiles/claude.toml": profileWithRuntime("ghost"),
	})
	_, err := resolve.Resolve(resolve.Input{Home: home, Profile: "claude"})
	if err == nil {
		t.Fatal("Resolve with missing runtime: want error, got nil")
	}
	if !strings.Contains(err.Error(), "\"ghost\"") {
		t.Errorf("error = %q, want it to quote the runtime name", err)
	}
}

// Profile requires an overlay that the runtime declares — resolves cleanly.
func TestResolve_OverlayDeclaredAndRequired(t *testing.T) {
	runtimeWithOverlay := minimalRuntime + "\n[compose.overlays]\nollama = \"compose.ollama.yml\"\n"
	profileRequiringOverlay := profileWithRuntime("web") + "\n[overlays]\nrequired = [\"ollama\"]\n"
	home := setupHome(t, map[string]string{
		"profiles/claude.toml":                         profileRequiringOverlay,
		"runtimes/web/" + config.RuntimeConfigFilename: runtimeWithOverlay,
	})
	r, err := resolve.Resolve(resolve.Input{Home: home, Profile: "claude"})
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if r.Runtime.Compose.Overlays["ollama"] != "compose.ollama.yml" {
		t.Errorf("ollama overlay = %q, want compose.ollama.yml", r.Runtime.Compose.Overlays["ollama"])
	}
}

// Profile requires an overlay the runtime does not list — resolve must
// error with both the overlay name and the runtime's path.
func TestResolve_ErrorOverlayUnknownToRuntime(t *testing.T) {
	profileRequiringGhost := profileWithRuntime("web") + "\n[overlays]\nrequired = [\"ghost\"]\n"
	home := setupHome(t, map[string]string{
		"profiles/claude.toml":                         profileRequiringGhost,
		"runtimes/web/" + config.RuntimeConfigFilename: minimalRuntime,
	})
	_, err := resolve.Resolve(resolve.Input{Home: home, Profile: "claude"})
	if err == nil {
		t.Fatal("Resolve() want error for unknown overlay, got nil")
	}
	if !strings.Contains(err.Error(), "\"ghost\"") {
		t.Errorf("error = %q, want it to quote the overlay name", err)
	}
	if !strings.Contains(err.Error(), "compose.overlays") {
		t.Errorf("error = %q, want it to mention compose.overlays", err)
	}
}

// LoadRuntime emits warnings for declared-but-missing overlay files;
// Resolve passes those warnings through on RuntimeWarnings.
func TestResolve_PassesRuntimeWarningsThrough(t *testing.T) {
	// gpu overlay declared but file not written.
	runtimeWithMissing := minimalRuntime + "\n[compose.overlays]\ngpu = \"compose.gpu.yml\"\n"
	home := setupHome(t, map[string]string{
		"profiles/claude.toml":                         profileWithRuntime("web"),
		"runtimes/web/" + config.RuntimeConfigFilename: runtimeWithMissing,
	})
	r, err := resolve.Resolve(resolve.Input{Home: home, Profile: "claude"})
	if err != nil {
		t.Fatalf("Resolve() error: %v", err)
	}
	if len(r.RuntimeWarnings) != 1 || !strings.Contains(r.RuntimeWarnings[0], "gpu") {
		t.Errorf("RuntimeWarnings = %v, want one mentioning gpu", r.RuntimeWarnings)
	}
}
