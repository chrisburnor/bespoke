package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/chrisburnor/bespoke/internal/config"
)

var homeCmd = &cobra.Command{
	Use:   "home",
	Short: "Print the resolved Bespoke home directory.",
	Long: "Print the resolved Bespoke home directory: $BESPOKE_HOME if set,\n" +
		"otherwise ~/.config/bespoke. The directory is not created by this command.",
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		home, err := config.Home()
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), home)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(homeCmd)
}
