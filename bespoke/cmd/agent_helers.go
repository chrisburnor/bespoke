package cmd

import (
	"github.com/spf13/cobra"
	"bespoke/internal/config"
	"bespoke/internal/resolve"
)

func resolveFromCmdFull(cmd *cobra.Command, args []string) (*resolve.Resolved, error) {
	home, err := config.Home()
	if err != nil {
		return nil, err
	}
	profilePath, _ := cmd.Flags().GetString("profile-path")
	profileName, _ := cmd.Flags().GetString("profile")
	return resolve.Resolve(resolve.Input{
		Home:        home,
		RepoPath:    args[0],
		ProfilePath: profilePath,
		ProfileName: profileName,
	})
}