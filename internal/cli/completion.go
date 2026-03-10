package cli

import (
	"github.com/spf13/cobra"

	"github.com/jtieri/mold/internal/kit"
)

func init() {
	completionCmd.AddCommand(completionBashCmd)
	completionCmd.AddCommand(completionZshCmd)
	completionCmd.AddCommand(completionFishCmd)
	rootCmd.AddCommand(completionCmd)
}

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish]",
	Short: "Generate shell completion scripts",
	Long: `Generate shell completion scripts for mold.

To load completions, choose the appropriate subcommand for your shell.`,
}

var completionBashCmd = &cobra.Command{
	Use:   "bash",
	Short: "Generate bash completion script",
	Long: `Generate bash completion script for mold.

To enable completions, add the following to your ~/.bashrc:

  eval "$(mold completion bash)"

Then restart your shell or source ~/.bashrc.`,
	Args:                  cobra.NoArgs,
	DisableFlagsInUseLine: true,
	RunE: func(cmd *cobra.Command, _ []string) error {
		return rootCmd.GenBashCompletion(cmd.Root().OutOrStdout())
	},
}

var completionZshCmd = &cobra.Command{
	Use:   "zsh",
	Short: "Generate zsh completion script",
	Long: `Generate zsh completion script for mold.

To enable completions, add the following to your ~/.zshrc:

  eval "$(mold completion zsh)"

Then restart your shell or source ~/.zshrc.`,
	Args:                  cobra.NoArgs,
	DisableFlagsInUseLine: true,
	RunE: func(cmd *cobra.Command, _ []string) error {
		return rootCmd.GenZshCompletion(cmd.Root().OutOrStdout())
	},
}

var completionFishCmd = &cobra.Command{
	Use:   "fish",
	Short: "Generate fish completion script",
	Long: `Generate fish completion script for mold.

To enable completions, run:

  mold completion fish > ~/.config/fish/completions/mold.fish

Then restart your shell or start a new session.`,
	Args:                  cobra.NoArgs,
	DisableFlagsInUseLine: true,
	RunE: func(cmd *cobra.Command, _ []string) error {
		return rootCmd.GenFishCompletion(cmd.Root().OutOrStdout(), true)
	},
}

// completeKitNames returns registered kit names for flag completion.
func completeKitNames(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
	return kit.List(), cobra.ShellCompDirectiveNoFileComp
}

// completeStackNames returns valid stack names for flag completion.
func completeStackNames(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
	return []string{"go", "rust", "next", "bare"}, cobra.ShellCompDirectiveNoFileComp
}

// completeToolNames returns valid tool names for flag completion.
func completeToolNames(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
	return []string{
		"claude", "codex", "cursor", "cline",
		"windsurf", "copilot", "aider", "gemini", "all",
	}, cobra.ShellCompDirectiveNoFileComp
}
