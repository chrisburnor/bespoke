package cmd

import (
	"github.com/spf13/cobra"
)

var runtimeNewCmd = &cobra.Command{
	Use:   "new [name]",
	Short: "Scaffold a new runtime definition.",
	Long: "Scaffold a new runtime definition in $BESPOKE_HOME/runtimes/<name>/.\n\n" +
		"Set $BESPOKE_HOME to '.bespoke/' for project local bespoke usage.",
	Run: func(cmd *cobra.Command, args []string) {
		printNotImplemented(cmd)
	},
}

func init() {
	runtimeCmd.AddCommand(runtimeNewCmd)
}
