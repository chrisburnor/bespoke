package cmd

import "github.com/spf13/cobra"

var profileCmd = &cobra.Command{
	Use:   "profile",
	Short: "Manage profile definitions (how Bespoke behaves in a given context).",
	Long: "A profile defines how Bespoke behaves in a given context: which commands\n" +
		"to use for the agent and shell, where to find the bootstrap script, what\n" +
		"documentation is available, and which runtime to use. Profiles can be\n" +
		"host-managed ($BESPOKE_HOME/profiles/<name>/profile.toml) or project-managed\n" +
		"(.bespoke/profile.toml in the repository).",
}

func init() {
	rootCmd.AddCommand(profileCmd)
}
