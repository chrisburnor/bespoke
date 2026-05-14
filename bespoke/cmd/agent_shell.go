package cmd

import "github.com/spf13/cobra"

var agentShellCmd = &cobra.Command{
	Use:   "shell [--profile <name> | --profile-path <path>] [--privileged] <repo-path>",
	Short: "Open an interactive shell inside the runtime.",
	Long: "Mounts the repository and starts the runtime, then opens an interactive shell\n" +
		"using `shell_command` from the resolved profile. Runs as the `agent` user by\n" +
		"default. --privileged opens the shell as the privileged user (useful for\n" +
		"debugging the runtime environment).",
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		printNotImplemented(cmd)
	},
}

func init() {
	addAgentProfileFlags(agentShellCmd)
	agentShellCmd.Flags().Bool("privileged", false, "open the shell as the privileged user instead of the agent user")
	agentCmd.AddCommand(agentShellCmd)
}
