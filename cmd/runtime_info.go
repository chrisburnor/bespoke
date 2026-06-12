package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/chrisburnor/bespoke/internal/config"
)

var runtimeInfoCmd = &cobra.Command{
	Use:   "info <runtime-name>",
	Short: "Show the parsed contents of a runtime config.",
	Long: "Parse $BESPOKE_HOME/runtimes/<name>/runtime_config.toml against the\n" +
		"Runtime schema and print the result as TOML, including default values\n" +
		"for any fields the source file omits. Unrecognised keys in the source\n" +
		"are reported on stderr.",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		home, err := config.Home()
		if err != nil {
			return err
		}
		name := args[0]
		rt, unknown, warnings, err := config.LoadRuntime(home, name)
		if err != nil {
			return err
		}
		source := filepath.Join(home, "runtimes", name, config.RuntimeConfigFilename)
		for _, w := range warnings {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s: %s\n", source, w)
		}
		return printConfig(cmd, source, rt, unknown)
	},
}

func init() {
	runtimeCmd.AddCommand(runtimeInfoCmd)
}
