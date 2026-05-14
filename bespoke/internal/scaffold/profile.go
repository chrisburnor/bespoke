package scaffold

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"bespoke/internal/config"
	"bespoke/internal/templates"
)

const (
	embeddedProfileTmpl = "data/profile.toml.tmpl"
	placeholder         = "FILL_ME_IN"
)

// NewProfile scaffolds a new host-managed profile at
// $BESPOKE_HOME/profiles/<name>.toml from the embedded profile template. The
// profile's `runtime` field is populated from [defaults].runtime in
// bespoke_config.toml if set, otherwise FILL_ME_IN. It errors if a profile of
// the same name already exists.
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
	if err := tmpl.Execute(&buf, struct{ Runtime string }{Runtime: runtime}); err != nil {
		return "", err
	}
	if err := os.WriteFile(target, buf.Bytes(), 0o644); err != nil {
		return "", err
	}
	return target, nil
}
