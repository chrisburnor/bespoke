package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/chrisburnor/bespoke/internal/scaffold"
)

var profileNewCmd = &cobra.Command{
	Use:   "new <name>",
	Short: "Scaffold a new profile definition.",
	Long: "Scaffold a new profile definition in $BESPOKE_HOME/profiles/<name>.toml.\n\n" +
		"Set $BESPOKE_HOME to '.bespoke/' for project local bespoke usage.",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := scaffold.NewProfile(args[0])
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "scaffolded profile at %s\n", path)
		return nil
	},
}

func init() {
	profileCmd.AddCommand(profileNewCmd)
}
