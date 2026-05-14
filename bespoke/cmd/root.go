package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "bespoke",
	Short: "Manage containerized, reproducible environments for agentic coding workflows.",
	Long: "Bespoke provides a professional, reproducible, and secure execution environment\n" +
		"for AI coding agents working on software projects. It is built around three\n" +
		"decoupled primitives: runtimes (container topology), profiles (how the agent\n" +
		"works in a given context), and the repository being worked on.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func printNotImplemented(cmd *cobra.Command) {
	fmt.Fprintf(cmd.OutOrStdout(), "%s: not yet implemented\n", cmd.CommandPath())
}
