package cmd

import "github.com/spf13/cobra"

var agentRunCmd = &cobra.Command{
	Use:   "run [--profile <name> | --profile-path <path>] <repo-path>",
	Short: "Launch an interactive agent session against a repository.",
	Long: "Mounts the repository at /workspace/src, starts the runtime, and launches\n" +
		"the agent interactive session using `agent_command` from the resolved profile.\n" +
		"Drops the user into the agent's REPL.",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		printNotImplemented(cmd)
	},
}

func init() {
	addAgentProfileFlags(agentRunCmd)
	agentCmd.AddCommand(agentRunCmd)
}
