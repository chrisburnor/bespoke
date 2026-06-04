package cmd

import (
	"fmt"

	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
)

// printConfig marshals v as TOML to cmd's stdout, prefixed by a comment naming
// the source path so the user can see what bespoke parsed (including zero-
// valued defaults). Unknown keys present in the source file go to stderr so
// stdout stays a valid TOML document.
func printConfig(cmd *cobra.Command, source string, v any, unknown []string) error {
	data, err := toml.Marshal(v)
	if err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "# parsed from %s\n%s", source, data)
	if len(unknown) > 0 {
		fmt.Fprintln(cmd.ErrOrStderr(), "\nwarning: unknown keys in source file (ignored):")
		for _, k := range unknown {
			fmt.Fprintf(cmd.ErrOrStderr(), "  - %s\n", k)
		}
	}
	return nil
}
