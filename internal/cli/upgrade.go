package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"

	"github.com/jtieri/mold/internal/config"
	"github.com/jtieri/mold/internal/kit"
	"github.com/jtieri/mold/internal/scaffold"
)

var upgradeFlags struct {
	dryRun bool
	force  bool
}

func init() {
	upgradeCmd.Flags().BoolVar(&upgradeFlags.dryRun, "dry-run", false, "Show what would change without writing")
	upgradeCmd.Flags().BoolVar(&upgradeFlags.force, "force", false, "Overwrite even if user-modified")

	rootCmd.AddCommand(upgradeCmd)
}

var upgradeCmd = &cobra.Command{
	Use:   "upgrade",
	Short: "Update kit files to latest version",
	Long: `Update scaffolded kit files in the current project to match the latest
embedded templates.

Reads .mold.toml to determine which kit, stack, and tools were used, then
compares each file against the latest template. User-modified files are
preserved unless --force is used.

Use --dry-run to preview changes without writing.`,
	Args: cobra.NoArgs,
	RunE: runUpgrade,
}

func runUpgrade(cmd *cobra.Command, _ []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// Load custom kits so they're available in the registry.
	registerCustomKits(cfg)

	// Use current directory as project dir.
	projectDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}

	// Read project metadata.
	meta, err := scaffold.ReadMetadata(projectDir)
	if err != nil {
		return fmt.Errorf("this directory does not appear to be a mold project (no %s found): %w",
			scaffold.MetadataFile, err)
	}

	// Resolve the kit.
	k, err := kit.Get(meta.Kit)
	if err != nil {
		return fmt.Errorf("unknown kit %q from %s — is it registered?", meta.Kit, scaffold.MetadataFile)
	}

	projectName := filepath.Base(projectDir)
	now := time.Now()
	data := &scaffold.TemplateData{
		ProjectName: projectName,
		Author:      cfg.Author,
		Description: "",
		TechStack:   meta.Stack,
		Date:        now.Format("2006-01-02"),
		Year:        now.Format("2006"),
		GoModule:    fmt.Sprintf("github.com/%s/%s", cfg.Author, projectName),
		Tools:       meta.Tools,
		UseBeads:    k.Name() == "beads",
	}

	opts := &scaffold.UpgradeOptions{
		ProjectDir: projectDir,
		Kit:        k,
		Meta:       meta,
		Data:       data,
		DryRun:     upgradeFlags.dryRun,
		Force:      upgradeFlags.force,
		Version:    version,
	}

	// Plan the upgrade.
	plans, err := scaffold.PlanUpgrade(opts)
	if err != nil {
		return fmt.Errorf("planning upgrade: %w", err)
	}

	// Print the plan.
	printUpgradePlan(plans, opts.DryRun)

	// Check if there's anything to do.
	hasWork := false
	for _, p := range plans {
		if p.Action == scaffold.ActionCreate || p.Action == scaffold.ActionUpdate {
			hasWork = true
			break
		}
	}
	if !hasWork {
		fmt.Println("\nAll files are up to date.")
		return nil
	}

	if opts.DryRun {
		return nil
	}

	// Apply the upgrade.
	if err := scaffold.ApplyUpgrade(opts, plans); err != nil {
		return fmt.Errorf("applying upgrade: %w", err)
	}

	fmt.Println("\nUpgrade complete.")
	return nil
}

func printUpgradePlan(plans []scaffold.FilePlan, dryRun bool) {
	if dryRun {
		fmt.Println("Upgrade plan (dry run):")
	} else {
		fmt.Println("Upgrading files:")
	}
	fmt.Println()

	for _, p := range plans {
		switch p.Action {
		case scaffold.ActionCreate:
			fmt.Printf("  + %s (new)\n", p.DstPath)
		case scaffold.ActionUpdate:
			fmt.Printf("  ~ %s (updated)\n", p.DstPath)
		case scaffold.ActionSkip:
			fmt.Printf("  ! %s (skipped — user-modified, use --force to overwrite)\n", p.DstPath)
		case scaffold.ActionUnchanged:
			fmt.Printf("  = %s (unchanged)\n", p.DstPath)
		}
	}
}
