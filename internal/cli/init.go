package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/jtieri/mold/internal/config"
	"github.com/jtieri/mold/internal/kit"
	_ "github.com/jtieri/mold/internal/kit" // register kits
	"github.com/jtieri/mold/internal/scaffold"
)

var initFlags struct {
	beads  bool
	stack  string
	tools  string
	force  bool
	dryRun bool
}

func init() {
	initCmd.Flags().BoolVar(&initFlags.beads, "beads", false, "Use the Beads kit (git-backed issue tracking)")
	initCmd.Flags().StringVar(&initFlags.stack, "stack", "", "Tech stack template (go, rust, next, bare)")
	initCmd.Flags().StringVar(&initFlags.tools, "tools", "", "AI tools to generate files for (comma-separated: claude,cursor,copilot,aider)")
	initCmd.Flags().BoolVar(&initFlags.force, "force", false, "Overwrite existing config files")
	initCmd.Flags().BoolVar(&initFlags.dryRun, "dry-run", false, "Show what would be created without writing")

	_ = initCmd.RegisterFlagCompletionFunc("stack", completeStackNames)
	_ = initCmd.RegisterFlagCompletionFunc("tools", completeToolNames)

	rootCmd.AddCommand(initCmd)
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Add AI config to an existing project",
	Long: `Add AI development configuration to an existing project directory.

Unlike "mold new", this command does not create a new directory, initialize
git, or create an initial commit. It adds kit files (CLAUDE.md, settings.json,
etc.) to the current working directory.

If config files already exist, use --force to overwrite them.`,
	Args: cobra.NoArgs,
	RunE: runInit,
}

func runInit(cmd *cobra.Command, _ []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// Determine kit
	kitName := cfg.DefaultKit
	if initFlags.beads {
		kitName = "beads"
	}
	k, err := kit.Get(kitName)
	if err != nil {
		return err
	}

	// Use current directory
	projectDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}
	projectName := filepath.Base(projectDir)

	// Determine stack
	stack := cfg.DefaultStack
	if initFlags.stack != "" {
		stack = initFlags.stack
	}

	// Determine tools
	tools := cfg.Tools
	if initFlags.tools != "" {
		tools = splitTools(initFlags.tools)
	}

	// Collect all destination paths from the kit, stack, and tools
	allFiles := k.Files()
	allFiles = append(allFiles, scaffold.StackFiles(stack)...)
	allFiles = append(allFiles, scaffold.ToolFiles(tools)...)

	// Check for conflicts (unless --force or --dry-run)
	if !initFlags.force && !initFlags.dryRun {
		var conflicts []string
		for _, tf := range allFiles {
			dst := filepath.Join(projectDir, tf.DstPath)
			if _, err := os.Stat(dst); err == nil {
				conflicts = append(conflicts, tf.DstPath)
			}
		}
		if len(conflicts) > 0 {
			fmt.Fprintln(os.Stderr, "The following files already exist:")
			for _, c := range conflicts {
				fmt.Fprintf(os.Stderr, "  %s\n", c)
			}
			return fmt.Errorf("existing files would be overwritten (use --force to overwrite)")
		}
	}

	fmt.Printf("Initializing AI config in '%s'...\n\n", projectName)

	result := scaffold.Run(
		context.Background(),
		scaffold.WithKit(k),
		scaffold.WithProjectName(projectName),
		scaffold.WithProjectDir(projectDir),
		scaffold.WithAuthor(cfg.Author),
		scaffold.WithTechStack(stack),
		scaffold.WithGitInit(false),
		scaffold.WithTools(tools),
		scaffold.WithDryRun(initFlags.dryRun),
		scaffold.WithVersion(version),
	)

	return result
}
