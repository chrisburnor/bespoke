package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/chrisburnor/bespoke/internal/scaffold"
)

var runtimeNewCmd = &cobra.Command{
	Use:   "new <name>",
	Short: "Scaffold a new runtime definition.",
	Long: "Scaffold a new runtime definition in $BESPOKE_HOME/runtimes/<name>/.\n\n" +
		"Set $BESPOKE_HOME to '.bespoke/' for project local bespoke usage.",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := scaffold.NewRuntime(args[0])
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "scaffolded runtime at %s\n", path)
		return nil
	},
}

func init() {
	runtimeCmd.AddCommand(runtimeNewCmd)
}
