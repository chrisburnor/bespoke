// Package config defines the schema types for Bespoke's global configuration,
// runtimes, and profiles, and provides helpers for loading them from
// $BESPOKE_HOME.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"

	"github.com/spf13/viper"
)

// Filename is the name of the global Bespoke configuration file inside
// $BESPOKE_HOME.
const Filename = "bespoke_config.toml"

// RuntimeConfigFilename is the name of the per-runtime configuration file
// inside $BESPOKE_HOME/runtimes/<name>/.
const RuntimeConfigFilename = "runtime_config.toml"

const (
	envBespokeHome = "BESPOKE_HOME"
	defaultHomeRel = ".config/bespoke"
)

// Home returns the resolved $BESPOKE_HOME directory, falling back to
// ~/.config/bespoke if the env var is unset.
func Home() (string, error) {
	if h := os.Getenv(envBespokeHome); h != "" {
		return h, nil
	}
	u, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(u, defaultHomeRel), nil
}

// Global is the schema for $BESPOKE_HOME/bespoke_config.toml.
type Global struct {
	Defaults Defaults `mapstructure:"defaults" toml:"defaults"`
	RateLimits RateLimits `mapstructure:"rate_limits" toml:"rate_limits"`
	Docker Docker `mapstructure:"docker" toml:"docker"`
}

type Defaults struct {
	Runtime      string `mapstructure:"runtime"       toml:"runtime"`
	RuntimeImage string `mapstructure:"runtime_image" toml:"runtime_image"`
	Profile      string `mapstructure:"profile"       toml:"profile"`
}

type RateLimits struct {
	PauseThreshold float64 `mapstructure:"pause_threshold" toml:"pause_threshold"`
}

type Docker struct {
	Cmd string `mapstructure:"cmd" toml:"cmd"`
}

// DefaultGlobal returns a Global with all default values set. LoadGlobal
// starts from this value before applying the user's TOML on top, so any
// field the user does not set keeps the default here. Add new defaults in
// this function rather than scattering them across conditionals.
func DefaultGlobal() Global {
	return Global{
		Docker: Docker{Cmd: "docker"},
	}
}

// ApplyDefaults satisfies the defaulter interface used by loadTOML; it
// replaces the receiver with DefaultGlobal() so subsequent unmarshaling
// overrides only the fields actually present in the source file.
func (g *Global) ApplyDefaults() { *g = DefaultGlobal() }

// Runtime is the schema for $BESPOKE_HOME/runtimes/<name>/runtime_config.toml.
type Runtime struct {
	Container RuntimeContainer `mapstructure:"container" toml:"container"`
	Compose   RuntimeCompose   `mapstructure:"compose"   toml:"compose"`
	Users     RuntimeUsers     `mapstructure:"users"     toml:"users"`
	Host      RuntimeHost      `mapstructure:"host"      toml:"host"`
}

type RuntimeContainer struct {
	Base string `mapstructure:"base" toml:"base"`
}

type RuntimeCompose struct {
	File     string            `mapstructure:"file"     toml:"file"`
	Overlays map[string]string `mapstructure:"overlays" toml:"overlays,omitempty"`
}

type RuntimeUsers struct {
	PrivilegedUser string `mapstructure:"privileged_user" toml:"privileged_user"`
	AgentUser      string `mapstructure:"agent_user"      toml:"agent_user"`
}

type RuntimeHost struct {
	UID string `mapstructure:"uid" toml:"uid"`
	GID string `mapstructure:"gid" toml:"gid"`
}

// DefaultRuntime returns a Runtime with default values applied. LoadRuntime
// uses ApplyDefaults to start from this value before the user's TOML is
// applied on top, so runtimes scaffolded before a field existed keep working.
func DefaultRuntime() Runtime {
	return Runtime{
		Compose: RuntimeCompose{File: "docker-compose.yml"},
	}
}

// ApplyDefaults satisfies the defaulter interface used by loadTOML.
func (r *Runtime) ApplyDefaults() { *r = DefaultRuntime() }

// Profile is the schema for a host-managed profile
// ($BESPOKE_HOME/profiles/<name>.toml) or a project-managed one
// (.bespoke/profile.toml in the repo).
type Profile struct {
	Runtime   string           `mapstructure:"runtime"   toml:"runtime"`
	Agent     ProfileAgent     `mapstructure:"agent"     toml:"agent"`
	Bootstrap ProfileBootstrap `mapstructure:"bootstrap" toml:"bootstrap"`
	Docs      ProfileDocs      `mapstructure:"docs"      toml:"docs"`
	Overlays  ProfileOverlays  `mapstructure:"overlays"  toml:"overlays"`
}

// ProfileOverlays declares which named compose overlays this profile
// requires from its runtime. Each name must appear in the runtime's
// [compose.overlays] map; resolution fails otherwise. Compose applies
// overlays in the order listed here (later files override earlier).
type ProfileOverlays struct {
	Required []string `mapstructure:"required" toml:"required"`
}

type ProfileAgent struct {
	AgentCommand   string `mapstructure:"agent_command"    toml:"agent_command"`
	ShellCommand   string `mapstructure:"shell_command"    toml:"shell_command"`
	AgentConfigDir string `mapstructure:"agent_config_dir" toml:"agent_config_dir"`
	AgentConfigEnv string `mapstructure:"agent_config_env" toml:"agent_config_env"`
}

type ProfileBootstrap struct {
	Path string `mapstructure:"path" toml:"path"`
}

type ProfileDocs struct {
	Path           string   `mapstructure:"path"            toml:"path"`
	AllowedSources []string `mapstructure:"allowed_sources" toml:"allowed_sources"`
}

// LoadGlobal reads $BESPOKE_HOME/bespoke_config.toml. If the file does not
// exist, it returns DefaultGlobal() with no error — callers decide whether
// that is fatal in their context. The returned unknown-keys slice lists any
// dotted keys in the file that the Global schema does not recognise.
func LoadGlobal(home string) (*Global, []string, error) {
	path := filepath.Join(home, Filename)
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		g := DefaultGlobal()
		return &g, nil, nil
	} else if err != nil {
		return nil, nil, err
	}
	return loadTOML[Global](path)
}

// LoadRuntime reads $BESPOKE_HOME/runtimes/<name>/runtime_config.toml.
// It returns the parsed runtime, a slice of unrecognised dotted keys (same
// shape as LoadGlobal), and a slice of human-readable warnings — currently
// "compose overlay points at a file that does not exist on disk." Warnings
// are informational; a missing overlay file only becomes a hard error if a
// profile actually requires that overlay (checked at resolve time).
func LoadRuntime(home, name string) (*Runtime, []string, []string, error) {
	runtimeDir := filepath.Join(home, "runtimes", name)
	path := filepath.Join(runtimeDir, RuntimeConfigFilename)
	rt, unknown, err := loadTOML[Runtime](path)
	if err != nil {
		return nil, nil, nil, err
	}
	warnings := overlayWarnings(runtimeDir, rt.Compose.Overlays)
	return rt, unknown, warnings, nil
}

// overlayWarnings stats each declared overlay file (relative to runtimeDir)
// and returns a warning string for any that do not resolve to a regular
// file. Sorted by overlay name so output is stable across runs.
func overlayWarnings(runtimeDir string, overlays map[string]string) []string {
	if len(overlays) == 0 {
		return nil
	}
	names := make([]string, 0, len(overlays))
	for name := range overlays {
		names = append(names, name)
	}
	sort.Strings(names)
	var warnings []string
	for _, name := range names {
		file := overlays[name]
		if file == "" {
			warnings = append(warnings, fmt.Sprintf("compose.overlays.%s: empty path", name))
			continue
		}
		full := filepath.Join(runtimeDir, file)
		info, err := os.Stat(full)
		if errors.Is(err, fs.ErrNotExist) {
			warnings = append(warnings, fmt.Sprintf("compose.overlays.%s: file %q does not exist", name, file))
			continue
		}
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("compose.overlays.%s: %v", name, err))
			continue
		}
		if info.IsDir() {
			warnings = append(warnings, fmt.Sprintf("compose.overlays.%s: %q is a directory", name, file))
		}
	}
	return warnings
}

// LoadProfile reads $BESPOKE_HOME/profiles/<name>.toml.
func LoadProfile(home, name string) (*Profile, []string, error) {
	path := filepath.Join(home, "profiles", name+".toml")
	return loadTOML[Profile](path)
}

// LoadProfileFile reads a profile from an explicit path. Used for
// project-managed profiles (.bespoke/profile.toml) and when --profile is
// passed a path rather than a bare name.
func LoadProfileFile(path string) (*Profile, []string, error) {
	return loadTOML[Profile](path)
}

// defaulter is implemented by config types that want their zero value
// pre-populated with defaults before TOML is applied on top.
type defaulter interface{ ApplyDefaults() }

func loadTOML[T any](path string) (*T, []string, error) {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("toml")
	if err := v.ReadInConfig(); err != nil {
		return nil, nil, err
	}
	var out T
	if d, ok := any(&out).(defaulter); ok {
		d.ApplyDefaults()
	}
	if err := v.Unmarshal(&out); err != nil {
		return nil, nil, err
	}
	return &out, unknownKeys(v, reflect.TypeOf(out)), nil
}

// unknownKeys returns the dotted keys present in v but absent from the
// mapstructure-tagged fields reachable through schemaType.
func unknownKeys(v *viper.Viper, schemaType reflect.Type) []string {
	allowed := allowedKeys(schemaType, "")
	var unknown []string
	for _, k := range v.AllKeys() {
		if _, ok := allowed[k]; !ok {
			unknown = append(unknown, k)
		}
	}
	sort.Strings(unknown)
	return unknown
}

// allowedKeys walks a struct type and returns the set of dotted keys reachable
// via its mapstructure tags. Nested structs recurse with their parent key
// prepended; everything else is treated as a leaf.
func allowedKeys(t reflect.Type, prefix string) map[string]struct{} {
	out := map[string]struct{}{}
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return out
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("mapstructure")
		if tag == "" || tag == "-" {
			continue
		}
		key := tag
		if prefix != "" {
			key = prefix + "." + tag
		}
		ft := f.Type
		for ft.Kind() == reflect.Ptr {
			ft = ft.Elem()
		}
		if ft.Kind() == reflect.Struct {
			for k := range allowedKeys(ft, key) {
				out[k] = struct{}{}
			}
			continue
		}
		out[key] = struct{}{}
	}
	return out
}
