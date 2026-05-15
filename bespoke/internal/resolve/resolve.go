// Package resolve implements profile and runtime resolution for `bespoke
// agent` commands. It is the single source of truth for the precedence
// rules described in docs/design.md §144 / §152.
package resolve

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"bespoke/internal/config"
)

// Input is what callers must supply to resolve a (profile, runtime) pair.
// RepoPath is accepted for forward-compatibility with project-managed
// configs (design.md §152 step 1) but currently unused.
type Input struct {
	Home        string
	RepoPath    string
	ProfilePath string
	ProfileName string
}

// Resolved is the output of Resolve. The Profile struct has any empty
// fields backfilled from [defaults] in bespoke_config.toml (only
// Profile.Runtime today); ProfilePath and RuntimePath point at the source
// files / directories actually used.
type Resolved struct {
	Profile     *config.Profile
	ProfilePath string
	Runtime     *config.Runtime
	RuntimePath string
}

// TODO: Delete this
// Error implements [error].
// func (r *Resolved) Error() string {
// 	panic("unimplemented")
// }

// Resolve picks a profile per design.md §144 (--profile-path,
// --profile, then [defaults].profile) and a runtime per §152 step 2
// ($BESPOKE_HOME/runtimes/<name>/). It returns a clear error when a
// referenced profile or runtime cannot be found.
func Resolve(in Input) (*Resolved, error) {
	g, _, err := config.LoadGlobal(in.Home)
	if err != nil {
		return nil, fmt.Errorf("loading global config: %w", err)
	}

	profilePath, err := resolveProfilePath(in, g)
	if err != nil {
		return nil, err
	}
	profile, _, err := config.LoadProfileFile(profilePath)
	if err != nil {
		return nil, fmt.Errorf("loading profile at %s: %w", profilePath, err)
	}

	if profile.Runtime == "" {
		profile.Runtime = g.Defaults.Runtime
	}
	if profile.Runtime == "" {
		return nil, fmt.Errorf("profile %s sets no runtime and bespoke_config.toml has no [defaults].runtime", profilePath)
	}

	runtimeDir := filepath.Join(in.Home, "runtimes", profile.Runtime)
	info, err := os.Stat(runtimeDir)
	if err != nil || !info.IsDir() {
		return nil, fmt.Errorf("runtime %q (referenced by %s) not found at %s", profile.Runtime, profilePath, runtimeDir)
	}
	runtime, _, err := config.LoadRuntime(in.Home, profile.Runtime)
	if err != nil {
		return nil, fmt.Errorf("loading runtime at %s: %w", runtimeDir, err)
	}

	return &Resolved{
		Profile:     profile,
		ProfilePath: profilePath,
		Runtime:     runtime,
		RuntimePath: runtimeDir,
	}, nil
}

func resolveProfilePath(in Input, g *config.Global) (string, error) {
	switch {
	case in.ProfilePath != "":
		if _, err := os.Stat(in.ProfilePath); err != nil {
			return "", fmt.Errorf("--profile-path %s: %w", in.ProfilePath, err)
		}
		return in.ProfilePath, nil
	case in.ProfileName != "":
		path := filepath.Join(in.Home, "profiles", in.ProfileName+".toml")
		if _, err := os.Stat(path); err != nil {
			return "", fmt.Errorf("profile %q not found at %s", in.ProfileName, path)
		}
		return path, nil
	}
	if g.Defaults.Profile == "" {
		return "", errors.New("no profile selected: pass --profile / --profile-path or set [defaults].profile in bespoke_config.toml")
	}
	path := filepath.Join(in.Home, "profiles", g.Defaults.Profile+".toml")
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("default profile %q (from bespoke_config.toml) not found at %s", g.Defaults.Profile, path)
	}
	return path, nil
}
