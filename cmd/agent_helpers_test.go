package cmd

import (
	"os"
	"os/user"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/chrisburnor/bespoke/internal/config"
	"github.com/chrisburnor/bespoke/internal/resolve"
)

func TestBuildComposeRun_ArgsAndEnv(t *testing.T) {
	in := composeInput{
		DockerCmd:   "docker",
		RuntimeDir:  "/home/me/.config/bespoke/runtimes/web",
		ComposeFile: "/home/me/.config/bespoke/runtimes/web/docker-compose.yml",
		RepoPath:    "/home/me/code/myrepo",
		HostUID:     "1000",
		HostGID:     "1000",
		CMD:         "claude --dangerously-skip-permissions",
		Privileged:  false,
	}
	name, args, env := buildComposeRun(in)

	if name != "docker" {
		t.Errorf("name = %q, want \"docker\"", name)
	}
	wantArgs := []string{
		"compose",
		"--project-directory", "/home/me/.config/bespoke/runtimes/web",
		"-f", "/home/me/.config/bespoke/runtimes/web/docker-compose.yml",
		"run", "--rm", "agent",
	}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("args = %v, want %v", args, wantArgs)
	}
	wantEnv := []string{
		"BESPOKE_RUNTIME_DIR=/home/me/.config/bespoke/runtimes/web",
		"BESPOKE_REPO_PATH=/home/me/code/myrepo",
		"HOST_UID=1000",
		"HOST_GID=1000",
		"CMD=claude --dangerously-skip-permissions",
		"BESPOKE_PRIVILEGED=0",
		"BESPOKE_AGENT_CONFIG_ENV=",
	}
	if !reflect.DeepEqual(env, wantEnv) {
		t.Errorf("env mismatch:\ngot:  %v\nwant: %v", env, wantEnv)
	}
}

func TestBuildComposeRun_AgentConfigInjectsVolumeAndEnv(t *testing.T) {
	in := composeInput{
		DockerCmd:      "docker",
		RuntimeDir:     "/rt",
		ComposeFile:    "/rt/docker-compose.yml",
		RepoPath:       "/repo",
		HostUID:        "1",
		HostGID:        "1",
		CMD:            "claude",
		AgentConfigDir: "/home/me/.config/bespoke/profiles/claude-agent-config",
		AgentConfigEnv: "CLAUDE_CONFIG_DIR",
	}
	_, args, env := buildComposeRun(in)
	wantArgs := []string{
		"compose",
		"--project-directory", "/rt",
		"-f", "/rt/docker-compose.yml",
		"run", "--rm",
		"--volume", "/home/me/.config/bespoke/profiles/claude-agent-config:/agent",
		"agent",
	}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("args mismatch:\ngot:  %v\nwant: %v", args, wantArgs)
	}
	if !slices.Contains(env, "BESPOKE_AGENT_CONFIG_ENV=CLAUDE_CONFIG_DIR") {
		t.Errorf("env = %v, want it to contain BESPOKE_AGENT_CONFIG_ENV=CLAUDE_CONFIG_DIR", env)
	}
}

func TestBuildComposeRun_NoVolumeWhenAgentConfigDirEmpty(t *testing.T) {
	in := composeInput{DockerCmd: "docker", AgentConfigEnv: "CLAUDE_CONFIG_DIR"}
	_, args, _ := buildComposeRun(in)
	for _, a := range args {
		if a == "--volume" {
			t.Errorf("args = %v, want no --volume flag when AgentConfigDir is empty", args)
		}
	}
}

func TestBuildComposeRun_PrivilegedFlagsEnv(t *testing.T) {
	_, _, env := buildComposeRun(composeInput{DockerCmd: "docker", Privileged: true})
	if !slices.Contains(env, "BESPOKE_PRIVILEGED=1") {
		t.Errorf("env = %v, want BESPOKE_PRIVILEGED=1", env)
	}
}

func TestBuildComposeRun_OverlaysAppearAfterBaseInDeclaredOrder(t *testing.T) {
	in := composeInput{
		DockerCmd:    "docker",
		RuntimeDir:   "/rt",
		ComposeFile:  "/rt/docker-compose.yml",
		OverlayFiles: []string{"/rt/compose.ollama.yml", "/rt/compose.gpu.yml"},
	}
	_, args, _ := buildComposeRun(in)
	wantArgs := []string{
		"compose",
		"--project-directory", "/rt",
		"-f", "/rt/docker-compose.yml",
		"-f", "/rt/compose.ollama.yml",
		"-f", "/rt/compose.gpu.yml",
		"run", "--rm", "agent",
	}
	if !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("args mismatch:\ngot:  %v\nwant: %v", args, wantArgs)
	}
}

func TestComposeInputFor_UsesRuntimeHostUIDGID(t *testing.T) {
	g := &config.Global{Docker: config.Docker{Cmd: "podman"}}
	r := &resolve.Resolved{
		Profile:     &config.Profile{},
		ProfilePath: "/tmp/profile.toml",
		Runtime: &config.Runtime{
			Compose: config.RuntimeCompose{File: "docker-compose.yml"},
			Host:    config.RuntimeHost{UID: "5000", GID: "5001"},
		},
		RuntimePath: "/tmp/runtime",
	}
	in, err := composeInputFor(g, r, "/tmp/repo", "claude", false)
	if err != nil {
		t.Fatalf("composeInputFor: %v", err)
	}
	if in.DockerCmd != "podman" {
		t.Errorf("DockerCmd = %q, want \"podman\"", in.DockerCmd)
	}
	if in.HostUID != "5000" || in.HostGID != "5001" {
		t.Errorf("HostUID/GID = %q/%q, want 5000/5001", in.HostUID, in.HostGID)
	}
	if in.CMD != "claude" {
		t.Errorf("CMD = %q, want \"claude\"", in.CMD)
	}
}

func TestComposeInputFor_FallsBackToCurrentUserWhenBlank(t *testing.T) {
	g := &config.Global{Docker: config.Docker{Cmd: "docker"}}
	r := &resolve.Resolved{
		Profile:     &config.Profile{},
		ProfilePath: "/tmp/profile.toml",
		Runtime: &config.Runtime{
			Compose: config.RuntimeCompose{File: "docker-compose.yml"},
			Host:    config.RuntimeHost{UID: "", GID: ""},
		},
		RuntimePath: "/tmp/runtime",
	}
	in, err := composeInputFor(g, r, "/tmp/repo", "bash", true)
	if err != nil {
		t.Fatalf("composeInputFor: %v", err)
	}
	u, err := user.Current()
	if err != nil {
		t.Fatalf("user.Current: %v", err)
	}
	if in.HostUID != u.Uid || in.HostGID != u.Gid {
		t.Errorf("HostUID/GID = %q/%q, want %q/%q (current user)", in.HostUID, in.HostGID, u.Uid, u.Gid)
	}
	if !in.Privileged {
		t.Error("Privileged = false, want true")
	}
}

func TestComposeInputFor_PassesAgentConfigFieldsThrough(t *testing.T) {
	g := &config.Global{Docker: config.Docker{Cmd: "docker"}}
	r := &resolve.Resolved{
		Profile: &config.Profile{Agent: config.ProfileAgent{
			AgentConfigDir: "/abs/agent-config",
			AgentConfigEnv: "CLAUDE_CONFIG_DIR",
		}},
		ProfilePath: "/tmp/profile.toml",
		Runtime: &config.Runtime{
			Compose: config.RuntimeCompose{File: "docker-compose.yml"},
			Host:    config.RuntimeHost{UID: "1", GID: "1"},
		},
		RuntimePath: "/tmp/runtime",
	}
	in, err := composeInputFor(g, r, "/abs/repo", "claude", false)
	if err != nil {
		t.Fatalf("composeInputFor: %v", err)
	}
	if in.AgentConfigDir != "/abs/agent-config" {
		t.Errorf("AgentConfigDir = %q, want /abs/agent-config", in.AgentConfigDir)
	}
	if in.AgentConfigEnv != "CLAUDE_CONFIG_DIR" {
		t.Errorf("AgentConfigEnv = %q, want CLAUDE_CONFIG_DIR", in.AgentConfigEnv)
	}
}

func TestComposeInputFor_ResolvesAbsolutePaths(t *testing.T) {
	g := &config.Global{Docker: config.Docker{Cmd: "docker"}}
	r := &resolve.Resolved{
		Profile:     &config.Profile{},
		ProfilePath: "/tmp/profile.toml",
		Runtime: &config.Runtime{
			Compose: config.RuntimeCompose{File: "compose.yaml"},
			Host:    config.RuntimeHost{UID: "1", GID: "1"},
		},
		RuntimePath: "/abs/runtime",
	}
	in, err := composeInputFor(g, r, "/abs/repo", "x", false)
	if err != nil {
		t.Fatalf("composeInputFor: %v", err)
	}
	if in.RuntimeDir != "/abs/runtime" {
		t.Errorf("RuntimeDir = %q, want /abs/runtime", in.RuntimeDir)
	}
	if in.RepoPath != "/abs/repo" {
		t.Errorf("RepoPath = %q, want /abs/repo", in.RepoPath)
	}
	if in.ComposeFile != "/abs/runtime/compose.yaml" {
		t.Errorf("ComposeFile = %q, want /abs/runtime/compose.yaml", in.ComposeFile)
	}
}

func TestComposeInputFor_ResolvesRequiredOverlays(t *testing.T) {
	rt := t.TempDir()
	for _, name := range []string{"compose.ollama.yml", "compose.gpu.yml"} {
		if err := os.WriteFile(filepath.Join(rt, name), []byte(""), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	g := &config.Global{Docker: config.Docker{Cmd: "docker"}}
	r := &resolve.Resolved{
		Profile: &config.Profile{Overlays: config.ProfileOverlays{
			Required: []string{"ollama", "gpu"},
		}},
		ProfilePath: "/tmp/profile.toml",
		Runtime: &config.Runtime{
			Compose: config.RuntimeCompose{
				File: "docker-compose.yml",
				Overlays: map[string]string{
					"ollama": "compose.ollama.yml",
					"gpu":    "compose.gpu.yml",
				},
			},
			Host: config.RuntimeHost{UID: "1", GID: "1"},
		},
		RuntimePath: rt,
	}
	in, err := composeInputFor(g, r, "/abs/repo", "x", false)
	if err != nil {
		t.Fatalf("composeInputFor: %v", err)
	}
	want := []string{
		filepath.Join(rt, "compose.ollama.yml"),
		filepath.Join(rt, "compose.gpu.yml"),
	}
	if !reflect.DeepEqual(in.OverlayFiles, want) {
		t.Errorf("OverlayFiles = %v, want %v", in.OverlayFiles, want)
	}
}

func TestComposeInputFor_MissingOverlayFileIsHardError(t *testing.T) {
	rt := t.TempDir()
	// Note: compose.ollama.yml is NOT written — runtime declares it, profile
	// requires it, but it's missing on disk.
	g := &config.Global{Docker: config.Docker{Cmd: "docker"}}
	r := &resolve.Resolved{
		Profile: &config.Profile{Overlays: config.ProfileOverlays{
			Required: []string{"ollama"},
		}},
		ProfilePath: "/tmp/profile.toml",
		Runtime: &config.Runtime{
			Compose: config.RuntimeCompose{
				File:     "docker-compose.yml",
				Overlays: map[string]string{"ollama": "compose.ollama.yml"},
			},
			Host: config.RuntimeHost{UID: "1", GID: "1"},
		},
		RuntimePath: rt,
	}
	_, err := composeInputFor(g, r, "/abs/repo", "x", false)
	if err == nil {
		t.Fatal("composeInputFor: want error for missing required overlay file, got nil")
	}
	if !strings.Contains(err.Error(), "ollama") {
		t.Errorf("error = %v, want it to mention the overlay name", err)
	}
}
