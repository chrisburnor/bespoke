package cmd

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/chrisburnor/bespoke/internal/config"
)

var verifyCmd = &cobra.Command{
	Use:   "verify",
	Short: "Validate the global config and every runtime/profile under $BESPOKE_HOME.",
	Long: "Parse $BESPOKE_HOME/bespoke_config.toml, every\n" +
		"runtimes/<name>/runtime_config.toml, and every profiles/<name>.toml.\n" +
		"Print one line per problem (parse error or unrecognised key) and exit\n" +
		"non-zero if any are found. With --silent-success, prints nothing when\n" +
		"all files validate cleanly.",
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		silent, err := cmd.Flags().GetBool("silent-success")
		if err != nil {
			return err
		}
		home, err := config.Home()
		if err != nil {
			return err
		}
		problems := collectProblems(home)
		out := cmd.OutOrStdout()
		if len(problems) == 0 {
			if !silent {
				fmt.Fprintln(out, "all files verified")
			}
			return nil
		}
		for _, p := range problems {
			fmt.Fprintln(cmd.ErrOrStderr(), p)
		}
		return fmt.Errorf("verification failed (%d problem(s))", len(problems))
	},
}

// collectProblems loads bespoke_config.toml, every runtime config, and every
// profile under home, returning one human-readable problem string per parse
// error or unrecognised key. Unknown keys are treated as problems here (unlike
// the info commands, which only warn) because verify exists to surface them.
func collectProblems(home string) []string {
	var problems []string

	globalPath := filepath.Join(home, config.Filename)
	if _, unknown, err := config.LoadGlobal(home); err != nil {
		problems = append(problems, fmt.Sprintf("%s: %v", globalPath, err))
	} else {
		for _, k := range unknown {
			problems = append(problems, fmt.Sprintf("%s: unknown key %q", globalPath, k))
		}
	}

	runtimes, err := listRuntimes(home)
	if err != nil {
		problems = append(problems, fmt.Sprintf("runtimes/: %v", err))
	}
	for _, name := range runtimes {
		path := filepath.Join(home, "runtimes", name, config.RuntimeConfigFilename)
		_, unknown, warnings, err := config.LoadRuntime(home, name)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", path, err))
			continue
		}
		for _, k := range unknown {
			problems = append(problems, fmt.Sprintf("%s: unknown key %q", path, k))
		}
		for _, w := range warnings {
			problems = append(problems, fmt.Sprintf("%s: %s", path, w))
		}
	}

	profiles, err := listProfiles(home)
	if err != nil {
		problems = append(problems, fmt.Sprintf("profiles/: %v", err))
	}
	for _, name := range profiles {
		path := filepath.Join(home, "profiles", name+".toml")
		_, unknown, err := config.LoadProfile(home, name)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", path, err))
			continue
		}
		for _, k := range unknown {
			problems = append(problems, fmt.Sprintf("%s: unknown key %q", path, k))
		}
	}

	return problems
}

func init() {
	verifyCmd.Flags().Bool("silent-success", false, "suppress output when no problems are found")
	rootCmd.AddCommand(verifyCmd)
}
