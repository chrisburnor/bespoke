package cmd

import (
	"github.com/spf13/cobra"
)

var profileNewCmd = &cobra.Command{
	Use:   "new [name]",
	Short: "Scaffold a new profile definition.",
	Long: "Scaffold a new profile definition in $BESPOKE_HOME/profiles/<name>/.\n\n" +
		"Set $BESPOKE_HOME to '.bespoke/' for project local bespoke usage.",
	Run: func(cmd *cobra.Command, args []string) {
		printNotImplemented(cmd)
	},
}

func init() {
	profileCmd.AddCommand(profileNewCmd)
}
