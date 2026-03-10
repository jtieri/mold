package cli

import (
	"github.com/spf13/cobra"
)

// version is set via ldflags at build time.
var version = "dev"

var rootCmd = &cobra.Command{
	Use:   "mold",
	Short: "AI project scaffolder — shape new projects from templates",
	Long: `mold scaffolds new projects for AI-assisted development, generating
instruction files, configuration, and directory structures optimized for
tools like Claude Code, Cursor, Copilot, and more.`,
}

func init() {
	rootCmd.AddCommand(versionCmd)
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version of mold",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Printf("mold %s\n", version)
	},
}

// RootCmd returns the root cobra.Command for use by documentation generators.
func RootCmd() *cobra.Command {
	return rootCmd
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}
