package cmd

import "github.com/spf13/cobra"

var runtimeCmd = &cobra.Command{
	Use:   "runtime",
	Short: "Manage runtime definitions (container topology for agent execution).",
	Long: "A runtime defines the container topology that the agent executes inside:\n" +
		"OS packages, networking, and workspace mounts. Runtimes can be host-managed\n" +
		"(stored in $BESPOKE_HOME/runtimes/<name>/) or project-local (stored in\n" +
		".bespoke/runtime/ inside the repository).",
}

func init() {
	rootCmd.AddCommand(runtimeCmd)
}
