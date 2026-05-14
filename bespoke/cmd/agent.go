package cmd

import "github.com/spf13/cobra"

var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Run agents, open shells, and bootstrap repositories inside a runtime.",
	Long: "Execution commands for working with a repository inside a Bespoke runtime.\n\n" +
		"All `agent` subcommands resolve a profile via the following order:\n" +
		"  1. --profile-path <path>  (explicit path)\n" +
		"  2. --profile <name>       (looked up in $BESPOKE_HOME/config.toml)\n" +
		"  3. .bespoke/profile.toml  (in the repository directory)\n" +
		"  4. Global defaults from $BESPOKE_HOME/config.toml",
}

func addAgentProfileFlags(cmd *cobra.Command) {
	cmd.Flags().String("profile", "", "name of a host-managed profile (looked up in $BESPOKE_HOME/config.toml)")
	cmd.Flags().String("profile-path", "", "explicit path to a profile.toml (intended for CI and one-off invocations)")
	cmd.MarkFlagsMutuallyExclusive("profile", "profile-path")
}

func init() {
	rootCmd.AddCommand(agentCmd)
}
