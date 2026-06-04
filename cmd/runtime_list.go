package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/spf13/cobra"

	"github.com/chrisburnor/bespoke/internal/config"
)

var runtimeListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available host-managed runtimes.",
	Long: "List the names of all runtimes scaffolded under\n" +
		"$BESPOKE_HOME/runtimes/. Each subdirectory is treated as one runtime.",
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		home, err := config.Home()
		if err != nil {
			return err
		}
		names, err := listRuntimes(home)
		if err != nil {
			return err
		}
		for _, n := range names {
			fmt.Fprintln(cmd.OutOrStdout(), n)
		}
		return nil
	},
}

// listRuntimes returns the sorted set of runtime names (subdirectories) under
// $BESPOKE_HOME/runtimes/. A missing runtimes/ directory is treated as empty,
// not an error, so a freshly-installed bespoke can still list cleanly.
func listRuntimes(home string) ([]string, error) {
	dir := filepath.Join(home, "runtimes")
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
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func init() {
	runtimeCmd.AddCommand(runtimeListCmd)
}
