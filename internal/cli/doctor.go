package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jtieri/mold/internal/doctor"
)

func init() {
	rootCmd.AddCommand(doctorCmd)
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check the health of an AI project setup",
	Long: `Inspect the current directory and verify that the AI project
configuration is correct. Checks for required files, valid JSON,
git initialization, and tool-specific configuration.`,
	RunE: runDoctor,
}

func runDoctor(cmd *cobra.Command, args []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}

	w := cmd.OutOrStdout()
	fmt.Fprintln(w, "Checking project health...")
	fmt.Fprintln(w)

	checks := doctor.RunChecks(dir)
	for _, c := range checks {
		fmt.Fprintf(w, "  [%s] %s\n", c.Status, c.Message)
	}

	ok, warn, fail := doctor.Summary(checks)
	fmt.Fprintln(w)
	fmt.Fprintf(w, "Summary: %d passed, %d warnings, %d errors\n", ok, warn, fail)

	if fail > 0 {
		// Silence usage and error output so cobra only sets exit code 1.
		cmd.SilenceUsage = true
		cmd.SilenceErrors = true
		return fmt.Errorf("%d check(s) failed", fail)
	}
	return nil
}
