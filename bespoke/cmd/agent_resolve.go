package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"bespoke/internal/config"
	"bespoke/internal/resolve"
)

var agentResolveCmd = &cobra.Command{
	Use:   "resolve <repo-path>",
	Short: "Print the resolved profile and runtime paths without running anything.",
	Long: "Debug command. Applies the profile-resolution order\n" +
		"(--profile-path, --profile, then [defaults].profile in\n" +
		"bespoke_config.toml) and the runtime-resolution order\n" +
		"($BESPOKE_HOME/runtimes/<name>/) and prints the source paths it picked.\n" +
		"Useful for verifying which files a real `bespoke agent run` would load.",
	Args:          cobra.ExactArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		home, err := config.Home()
		if err != nil {
			return err
		}
		profilePath, _ := cmd.Flags().GetString("profile-path")
		profileName, _ := cmd.Flags().GetString("profile")
		r, err := resolve.Resolve(resolve.Input{
			Home:        home,
			RepoPath:    args[0],
			ProfilePath: profilePath,
			ProfileName: profileName,
		})
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "profile: %s\nruntime: %s\n", r.ProfilePath, r.RuntimePath)
		return nil
	},
}

func init() {
	addAgentProfileFlags(agentResolveCmd)
	agentCmd.AddCommand(agentResolveCmd)
}
