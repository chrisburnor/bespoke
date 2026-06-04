package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/chrisburnor/bespoke/internal/config"
)

var profileListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available host-managed profiles.",
	Long: "List the names of all profiles scaffolded under\n" +
		"$BESPOKE_HOME/profiles/. Each *.toml file is treated as one profile;\n" +
		"the name is the filename without its .toml suffix.",
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		home, err := config.Home()
		if err != nil {
			return err
		}
		names, err := listProfiles(home)
		if err != nil {
			return err
		}
		for _, n := range names {
			fmt.Fprintln(cmd.OutOrStdout(), n)
		}
		return nil
	},
}

// listProfiles returns the sorted set of profile names (*.toml files, suffix
// stripped) under $BESPOKE_HOME/profiles/. A missing profiles/ directory is
// treated as empty, not an error.
func listProfiles(home string) ([]string, error) {
	dir := filepath.Join(home, "profiles")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if !strings.HasSuffix(n, ".toml") {
			continue
		}
		names = append(names, strings.TrimSuffix(n, ".toml"))
	}
	sort.Strings(names)
	return names, nil
}

func init() {
	profileCmd.AddCommand(profileListCmd)
}
