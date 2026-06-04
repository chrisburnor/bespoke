package cmd

import (
	"fmt"
	"runtime/debug"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print build information for this bespoke binary.",
	Long: "Print the module version, VCS commit, and Go toolchain version embedded in\n" +
		"this binary. Bespoke is pre-alpha and not formally versioned, so the commit\n" +
		"SHA is the most reliable build identifier when filing bug reports.",
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		bi, ok := debug.ReadBuildInfo()
		if !ok {
			return fmt.Errorf("no build info embedded in this binary")
		}

		var revision, buildTime string
		var modified bool
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				revision = s.Value
			case "vcs.modified":
				modified = s.Value == "true"
			case "vcs.time":
				buildTime = s.Value
			}
		}

		out := cmd.OutOrStdout()
		fmt.Fprintf(out, "bespoke %s\n", bi.Main.Version)
		if revision != "" {
			suffix := ""
			if modified {
				suffix = " (dirty)"
			}
			fmt.Fprintf(out, "commit: %s%s\n", revision, suffix)
		}
		if buildTime != "" {
			fmt.Fprintf(out, "built:  %s\n", buildTime)
		}
		fmt.Fprintf(out, "go:     %s\n", bi.GoVersion)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
