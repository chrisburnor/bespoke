package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/chrisburnor/bespoke/internal/config"
)

var profileEditCmd = &cobra.Command{
	Use:   "edit <profile-name>",
	Short: "Open a profile's TOML in $EDITOR.",
	Long: "Resolves $BESPOKE_HOME/profiles/<name>.toml and launches the editor\n" +
		"named by $VISUAL (preferred) or $EDITOR. Errors if neither env var is\n" +
		"set or if the profile does not exist.",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		home, err := config.Home()
		if err != nil {
			return err
		}
		name := args[0]
		path := filepath.Join(home, "profiles", name+".toml")
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("profile %q: %w", name, err)
		}
		return openInEditor(path)
	},
}

func init() {
	profileCmd.AddCommand(profileEditCmd)
}
