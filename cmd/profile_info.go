package cmd

import (
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/chrisburnor/bespoke/internal/config"
)

var profileInfoCmd = &cobra.Command{
	Use:   "info <profile-name>",
	Short: "Show the parsed contents of a profile.",
	Long: "Parse $BESPOKE_HOME/profiles/<name>.toml against the Profile schema\n" +
		"and print the result as TOML, including default values for any fields\n" +
		"the source file omits. Unrecognised keys in the source are reported on\n" +
		"stderr.",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		home, err := config.Home()
		if err != nil {
			return err
		}
		name := args[0]
		p, unknown, err := config.LoadProfile(home, name)
		if err != nil {
			return err
		}
		source := filepath.Join(home, "profiles", name+".toml")
		return printConfig(cmd, source, p, unknown)
	},
}

func init() {
	profileCmd.AddCommand(profileInfoCmd)
}
