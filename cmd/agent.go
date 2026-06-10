package cmd

import "github.com/spf13/cobra"

var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Run agents, open shells, and bootstrap repositories inside a runtime.",
	Long: "Execution commands for working with a repository inside a Bespoke runtime.\n\n" +
		"All `agent` subcommands resolve a profile via the following order:\n" +
		"  1. --profile <value>  (bare name -> $BESPOKE_HOME/profiles/<name>.toml;\n" +
		"                         value containing '/' -> path to a profile.toml)\n" +
		"  2. [defaults].profile (from $BESPOKE_HOME/bespoke_config.toml)\n\n" +
		"The runtime named by the resolved profile is then looked up at\n" +
		"$BESPOKE_HOME/runtimes/<name>/. If the profile sets no runtime, the\n" +
		"name falls back to [defaults].runtime in bespoke_config.toml.",
}

func addAgentProfileFlags(cmd *cobra.Command) {
	cmd.Flags().String("profile", "", "profile name (looked up at $BESPOKE_HOME/profiles/<name>.toml) or path to a profile.toml when the value contains a '/'")
}

func init() {
	rootCmd.AddCommand(agentCmd)
}
