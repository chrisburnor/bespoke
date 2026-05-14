package cmd

import (
	"errors"

	"github.com/spf13/cobra"
)

var profileNewLocal bool

var profileNewCmd = &cobra.Command{
	Use:   "new [name]",
	Short: "Scaffold a new profile definition.",
	Long: "Scaffold a new profile definition.\n\n" +
		"Without --local, scaffolds a host-managed profile in $BESPOKE_HOME/profiles/<name>/.\n" +
		"With --local, scaffolds a project-managed profile at .bespoke/profile.toml in\n" +
		"the current repository. The two forms are mutually exclusive.",
	Args: func(cmd *cobra.Command, args []string) error {
		if profileNewLocal && len(args) > 0 {
			return errors.New("cannot specify both <name> and --local")
		}
		if !profileNewLocal && len(args) != 1 {
			return errors.New("requires exactly one of <name> or --local")
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		printNotImplemented(cmd)
	},
}

func init() {
	profileNewCmd.Flags().BoolVar(&profileNewLocal, "local", false, "scaffold a project-managed profile at .bespoke/profile.toml")
	profileCmd.AddCommand(profileNewCmd)
}
