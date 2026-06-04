package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// verbose controls whether cobra's full error output (the `Error: <msg>`
// prefix and the command's usage block) is shown. Off by default — we print
// a terse one-line error ourselves and skip the usage block, which is rarely
// useful for runtime failures like "no such profile" or "docker daemon not
// running". Turn it on with -v / --verbose when debugging.
var verbose bool

var rootCmd = &cobra.Command{
	Use:   "bespoke",
	Short: "Manage containerized, reproducible environments for agentic coding workflows.",
	Long: "Bespoke provides a professional, reproducible, and secure execution environment\n" +
		"for AI coding agents working on software projects. It is built around three\n" +
		"decoupled primitives: runtimes (container topology), profiles (how the agent\n" +
		"works in a given context), and the repository being worked on.",
	SilenceErrors: true,
	SilenceUsage:  true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if verbose {
			cmd.Root().SilenceErrors = false
			cmd.Root().SilenceUsage = false
		}
		return nil
	},
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false,
		"show cobra's full error output (Error: prefix and usage block) on failure")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		// In verbose mode cobra has already printed the error (and usage).
		// In normal mode it stayed silent, so we print the message ourselves.
		if !verbose {
			fmt.Fprintln(os.Stderr, err)
		}
		os.Exit(1)
	}
}

func printNotImplemented(cmd *cobra.Command) {
	fmt.Fprintf(cmd.OutOrStdout(), "%s: not yet implemented\n", cmd.CommandPath())
}
