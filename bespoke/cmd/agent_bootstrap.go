package cmd

import (
	"github.com/spf13/cobra"

	"bespoke/internal/config"
)

var agentBootstrapCmd = &cobra.Command{
	Use:   "bootstrap [--profile <name> | --profile-path <path>] [--privileged] <repo-path>",
	Short: "Run the repository's bootstrap script inside the runtime.",
	Long: "Mounts the repository and starts the runtime, then executes the bootstrap\n" +
		"script specified in the resolved profile's [bootstrap] path. Runs as the\n" +
		"`agent` user by default. --privileged runs as the privileged user, required\n" +
		"for bootstrap scripts that install OS-level packages.\n\n" +
		"Bootstrap is not run automatically by `bespoke agent run`; it is an explicit,\n" +
		"operator-initiated step.",
	Args:          cobra.ExactArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		privileged, _ := cmd.Flags().GetBool("privileged")
		return runAgent(cmd, args,
			func(p *config.Profile) string { return p.Bootstrap.Path },
			"bootstrap.path", privileged)
	},
}

func init() {
	addAgentProfileFlags(agentBootstrapCmd)
	agentBootstrapCmd.Flags().Bool("privileged", false, "run bootstrap as the privileged user instead of the agent user")
	agentCmd.AddCommand(agentBootstrapCmd)
}
