package cmd

import (
	"github.com/spf13/cobra"

	"bespoke/internal/config"
)

var agentRunCmd = &cobra.Command{
	Use:   "run [--profile <name> | --profile-path <path>] <repo-path>",
	Short: "Launch an interactive agent session against a repository.",
	Long: "Mounts the repository at /workspace/src, starts the runtime, and launches\n" +
		"the agent interactive session using `agent_command` from the resolved profile.\n" +
		"Drops the user into the agent's REPL.",
	Args:          cobra.ExactArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runAgent(cmd, args,
			func(p *config.Profile) string { return p.Agent.AgentCommand },
			"agent.agent_command", false)
	},
}

func init() {
	addAgentProfileFlags(agentRunCmd)
	agentCmd.AddCommand(agentRunCmd)
}
