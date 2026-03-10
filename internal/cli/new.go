package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"

	"github.com/jtieri/mold/internal/config"
	"github.com/jtieri/mold/internal/kit"
	_ "github.com/jtieri/mold/internal/kit" // register kits
	"github.com/jtieri/mold/internal/scaffold"
	"github.com/jtieri/mold/internal/tui"
)

var newFlags struct {
	beads       bool
	kit         string
	stack       string
	path        string
	noGit       bool
	dryRun      bool
	here        bool
	tools       string
	interactive bool
	noBeads     bool
}

func init() {
	newCmd.Flags().BoolVar(&newFlags.beads, "beads", false, "Use the Beads kit (git-backed issue tracking)")
	newCmd.Flags().StringVar(&newFlags.kit, "kit", "", "Kit to use: original, beads, forge, or a custom kit name")
	newCmd.Flags().StringVar(&newFlags.stack, "stack", "", "Tech stack template (go, rust, next, bare)")
	newCmd.Flags().StringVar(&newFlags.path, "path", "", "Parent directory for the project")
	newCmd.Flags().BoolVar(&newFlags.noGit, "no-git", false, "Skip git init")
	newCmd.Flags().BoolVar(&newFlags.dryRun, "dry-run", false, "Show what would be created without writing")
	newCmd.Flags().BoolVar(&newFlags.here, "here", false, "Scaffold in the current directory")
	newCmd.Flags().StringVar(&newFlags.tools, "tools", "", "AI tools to generate files for (comma-separated: claude,cursor,copilot,aider)")
	newCmd.Flags().BoolVarP(&newFlags.interactive, "interactive", "i", false, "Interactive TUI wizard for project creation")
	newCmd.Flags().BoolVar(&newFlags.noBeads, "no-beads", false, "Disable beads issue tracking (forge kit)")

	_ = newCmd.RegisterFlagCompletionFunc("kit", completeKitNames)
	_ = newCmd.RegisterFlagCompletionFunc("stack", completeStackNames)
	_ = newCmd.RegisterFlagCompletionFunc("tools", completeToolNames)

	rootCmd.AddCommand(newCmd)
}

var newCmd = &cobra.Command{
	Use:   "new [project-name]",
	Short: "Create a new AI-ready project",
	Long: `Scaffold a new project with AI development configuration.

By default, creates a project using the Original kit with Claude Code
instruction files. Use --kit to select any built-in or custom kit,
--beads for git-backed issue tracking, --stack to select a tech stack,
and --tools to generate files for additional AI tools.

Built-in kits:
  original   Claude Code instruction files and commands (default)
  beads      Original kit + git-backed issue tracking via beads
  forge      Product lifecycle orchestration — AI-powered workflow
             from ideation to launch (includes beads by default)`,
	Example: `  # Create a project with the default (original) kit
  mold new my-app

  # Create a project with the forge kit (full product lifecycle)
  mold new my-product --kit forge

  # Create a project with forge but without beads issue tracking
  mold new my-product --kit forge --no-beads

  # Create a project with the beads kit
  mold new my-app --kit beads --stack go

  # Interactive mode
  mold new -i`,
	Args: func(cmd *cobra.Command, args []string) error {
		if newFlags.here || newFlags.interactive {
			return nil
		}
		if len(args) < 1 {
			return fmt.Errorf("project name is required (or use --here for current directory, -i for interactive mode)")
		}
		return nil
	},
	RunE: runNew,
}

func runNew(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// Load custom kits from config into the registry.
	registerCustomKits(cfg)

	// Interactive mode: launch TUI wizard.
	if newFlags.interactive {
		return runNewInteractive(cfg, args)
	}

	// Determine kit: --kit flag takes priority, then --beads, then default.
	kitName := cfg.DefaultKit
	if newFlags.kit != "" {
		kitName = newFlags.kit
	} else if newFlags.beads {
		kitName = "beads"
	}
	k, err := kit.Get(kitName)
	if err != nil {
		return fmt.Errorf("unknown kit %q — run 'mold kit list' to see available kits", kitName)
	}

	// Determine project name and directory
	var projectName, projectDir string
	if newFlags.here {
		wd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("getting working directory: %w", err)
		}
		projectName = filepath.Base(wd)
		projectDir = wd
	} else {
		projectName = args[0]
		parent := newFlags.path
		if parent == "" {
			parent, err = os.Getwd()
			if err != nil {
				return fmt.Errorf("getting working directory: %w", err)
			}
		}
		projectDir = filepath.Join(parent, projectName)
	}

	// Check if directory already exists and is non-empty
	if !newFlags.here && !newFlags.dryRun {
		if entries, err := os.ReadDir(projectDir); err == nil && len(entries) > 0 {
			return fmt.Errorf("directory %s already exists and is not empty", projectDir)
		}
	}

	// Determine stack
	stack := cfg.DefaultStack
	if newFlags.stack != "" {
		stack = newFlags.stack
	}

	// Determine tools
	tools := cfg.Tools
	if newFlags.tools != "" {
		tools = splitTools(newFlags.tools)
	}

	// Determine UseBeads: beads kit always enables it, forge kit enables by
	// default unless --no-beads is passed, other kits disable it.
	var useBeads bool
	switch kitName {
	case "beads":
		useBeads = true
	case "forge":
		useBeads = !newFlags.noBeads
	}

	fmt.Printf("Creating project '%s'...\n\n", projectName)

	return scaffold.Run(
		context.Background(),
		scaffold.WithKit(k),
		scaffold.WithProjectName(projectName),
		scaffold.WithProjectDir(projectDir),
		scaffold.WithAuthor(cfg.Author),
		scaffold.WithTechStack(stack),
		scaffold.WithGitInit(!newFlags.noGit && cfg.GitInit),
		scaffold.WithTools(tools),
		scaffold.WithDryRun(newFlags.dryRun),
		scaffold.WithVersion(version),
		scaffold.WithUseBeads(useBeads),
	)
}

// runNewInteractive launches the TUI wizard and then calls scaffold.Run().
func runNewInteractive(cfg *config.Config, args []string) error {
	// TTY check: bail out if stdin is not a terminal.
	if !isatty.IsTerminal(os.Stdin.Fd()) && !isatty.IsCygwinTerminal(os.Stdin.Fd()) {
		return fmt.Errorf("interactive mode requires a TTY — use flags instead (e.g. mold new my-app --kit original --stack go)")
	}

	// If project name was provided as an argument, pass it through.
	projectName := ""
	if len(args) > 0 {
		projectName = args[0]
	}

	result, err := tui.RunWizard(projectName, kit.List())
	if err != nil {
		return err
	}

	// Resolve kit from result.
	k, err := kit.Get(result.Kit)
	if err != nil {
		return fmt.Errorf("unknown kit %q — run 'mold kit list' to see available kits", result.Kit)
	}

	// Determine project directory.
	parent := newFlags.path
	if parent == "" {
		parent, err = os.Getwd()
		if err != nil {
			return fmt.Errorf("getting working directory: %w", err)
		}
	}
	projectDir := filepath.Join(parent, result.ProjectName)

	// Check if directory already exists and is non-empty.
	if !newFlags.dryRun {
		if entries, err := os.ReadDir(projectDir); err == nil && len(entries) > 0 {
			return fmt.Errorf("directory %s already exists and is not empty", projectDir)
		}
	}

	// Determine UseBeads from wizard result and kit type.
	useBeads := result.UseBeads
	if result.Kit == "beads" {
		useBeads = true // always for beads kit
	}

	fmt.Printf("\nCreating project '%s'...\n\n", result.ProjectName)

	return scaffold.Run(
		context.Background(),
		scaffold.WithKit(k),
		scaffold.WithProjectName(result.ProjectName),
		scaffold.WithProjectDir(projectDir),
		scaffold.WithAuthor(cfg.Author),
		scaffold.WithTechStack(result.Stack),
		scaffold.WithGitInit(result.GitInit),
		scaffold.WithTools(result.Tools),
		scaffold.WithDryRun(newFlags.dryRun),
		scaffold.WithVersion(version),
		scaffold.WithUseBeads(useBeads),
	)
}

func splitTools(s string) []string {
	if s == "" {
		return nil
	}
	var tools []string
	for _, part := range strings.Split(s, ",") {
		t := strings.TrimSpace(part)
		if t != "" {
			tools = append(tools, t)
		}
	}
	return tools
}
