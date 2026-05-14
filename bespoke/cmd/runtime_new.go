package cmd

import (
	"errors"

	"github.com/spf13/cobra"
)

var runtimeNewLocal bool

var runtimeNewCmd = &cobra.Command{
	Use:   "new [name]",
	Short: "Scaffold a new runtime definition.",
	Long: "Scaffold a new runtime definition.\n\n" +
		"Without --local, scaffolds a host-managed runtime in $BESPOKE_HOME/runtimes/<name>/.\n" +
		"With --local, scaffolds a project-local runtime in .bespoke/runtime/ in the\n" +
		"current repository. The two forms are mutually exclusive.",
	Args: func(cmd *cobra.Command, args []string) error {
		if runtimeNewLocal && len(args) > 0 {
			return errors.New("cannot specify both <name> and --local")
		}
		if !runtimeNewLocal && len(args) != 1 {
			return errors.New("requires exactly one of <name> or --local")
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		printNotImplemented(cmd)
	},
}

func init() {
	runtimeNewCmd.Flags().BoolVar(&runtimeNewLocal, "local", false, "scaffold a project-local runtime in .bespoke/runtime/")
	runtimeCmd.AddCommand(runtimeNewCmd)
}
