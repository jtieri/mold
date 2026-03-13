package kit

import (
	"context"
	"io/fs"

	"github.com/jtieri/mold/templates"
)

// ForgeKit scaffolds a product lifecycle orchestration workspace with
// AI-powered workflow from ideation to launch.
type ForgeKit struct {
	// BdInstaller handles bd CLI detection and installation.
	// If nil, the default installer from beads.go is used.
	BdInstaller Installer

	// useBeads controls whether beads issue tracking is enabled.
	// Set by the scaffold engine before calling PostInstall.
	useBeads bool
}

func init() {
	Register(&ForgeKit{})
}

// Name returns "forge".
func (k *ForgeKit) Name() string { return "forge" }

// Description returns a human-readable description.
func (k *ForgeKit) Description() string {
	return "Product lifecycle orchestration — AI-powered workflow from ideation to launch"
}

// SetUseBeads configures whether beads issue tracking is enabled.
func (k *ForgeKit) SetUseBeads(b bool) { k.useBeads = b }

// Files returns the template files for the forge kit.
func (k *ForgeKit) Files() []TemplateFile {
	files := []TemplateFile{
		// Root-level files
		{SrcPath: "forge/CLAUDE.md.tmpl", DstPath: "CLAUDE.md", IsTemplate: true},
		{SrcPath: "forge/ARCHITECTURE.md.tmpl", DstPath: "ARCHITECTURE.md", IsTemplate: true},
		{SrcPath: "forge/FORGE-GUIDE.md.tmpl", DstPath: "FORGE-GUIDE.md", IsTemplate: true},

		// Claude commands
		{SrcPath: "forge/commands/define.md", DstPath: ".claude/commands/define.md", IsTemplate: false},
		{SrcPath: "forge/commands/delegate.md.tmpl", DstPath: ".claude/commands/delegate.md", IsTemplate: true},
		{SrcPath: "forge/commands/design.md", DstPath: ".claude/commands/design.md", IsTemplate: false},
		{SrcPath: "forge/commands/develop.md.tmpl", DstPath: ".claude/commands/develop.md", IsTemplate: true},
		{SrcPath: "forge/commands/ideate.md", DstPath: ".claude/commands/ideate.md", IsTemplate: false},
		{SrcPath: "forge/commands/iterate.md", DstPath: ".claude/commands/iterate.md", IsTemplate: false},
		{SrcPath: "forge/commands/launch.md", DstPath: ".claude/commands/launch.md", IsTemplate: false},
		{SrcPath: "forge/commands/research.md", DstPath: ".claude/commands/research.md", IsTemplate: false},
		{SrcPath: "forge/commands/session-end.md.tmpl", DstPath: ".claude/commands/session-end.md", IsTemplate: true},
		{SrcPath: "forge/commands/session-start.md.tmpl", DstPath: ".claude/commands/session-start.md", IsTemplate: true},
		{SrcPath: "forge/commands/status.md.tmpl", DstPath: ".claude/commands/status.md", IsTemplate: true},
		{SrcPath: "forge/commands/test.md.tmpl", DstPath: ".claude/commands/test.md", IsTemplate: true},

		// Forge lifecycle — top-level
		{SrcPath: "forge/forge/FORGE.md.tmpl", DstPath: "forge/FORGE.md", IsTemplate: true},

		// 01-ideation
		{SrcPath: "forge/forge/01-ideation/README.md", DstPath: "forge/01-ideation/README.md", IsTemplate: false},
		{SrcPath: "forge/forge/01-ideation/ideas.md", DstPath: "forge/01-ideation/ideas.md", IsTemplate: false},
		{SrcPath: "forge/forge/01-ideation/screening.md", DstPath: "forge/01-ideation/screening.md", IsTemplate: false},

		// 02-research
		{SrcPath: "forge/forge/02-research/README.md", DstPath: "forge/02-research/README.md", IsTemplate: false},
		{SrcPath: "forge/forge/02-research/competitive-landscape.md", DstPath: "forge/02-research/competitive-landscape.md", IsTemplate: false},
		{SrcPath: "forge/forge/02-research/market-analysis.md", DstPath: "forge/02-research/market-analysis.md", IsTemplate: false},
		{SrcPath: "forge/forge/02-research/user-personas.md", DstPath: "forge/02-research/user-personas.md", IsTemplate: false},

		// 03-product-definition
		{SrcPath: "forge/forge/03-product-definition/README.md", DstPath: "forge/03-product-definition/README.md", IsTemplate: false},
		{SrcPath: "forge/forge/03-product-definition/mvp-scope.md", DstPath: "forge/03-product-definition/mvp-scope.md", IsTemplate: false},
		{SrcPath: "forge/forge/03-product-definition/prd.md", DstPath: "forge/03-product-definition/prd.md", IsTemplate: false},
		{SrcPath: "forge/forge/03-product-definition/roadmap.md", DstPath: "forge/03-product-definition/roadmap.md", IsTemplate: false},

		// 04-design
		{SrcPath: "forge/forge/04-design/README.md", DstPath: "forge/04-design/README.md", IsTemplate: false},
		{SrcPath: "forge/forge/04-design/api-design.md", DstPath: "forge/04-design/api-design.md", IsTemplate: false},
		{SrcPath: "forge/forge/04-design/architecture.md", DstPath: "forge/04-design/architecture.md", IsTemplate: false},
		{SrcPath: "forge/forge/04-design/tech-stack.md", DstPath: "forge/04-design/tech-stack.md", IsTemplate: false},
		{SrcPath: "forge/forge/04-design/wireframes.md", DstPath: "forge/04-design/wireframes.md", IsTemplate: false},

		// 05-development
		{SrcPath: "forge/forge/05-development/README.md", DstPath: "forge/05-development/README.md", IsTemplate: false},
		{SrcPath: "forge/forge/05-development/changelog.md", DstPath: "forge/05-development/changelog.md", IsTemplate: false},
		{SrcPath: "forge/forge/05-development/decisions.md", DstPath: "forge/05-development/decisions.md", IsTemplate: false},
		{SrcPath: "forge/forge/05-development/sprint-backlog.md", DstPath: "forge/05-development/sprint-backlog.md", IsTemplate: false},

		// 06-testing
		{SrcPath: "forge/forge/06-testing/README.md", DstPath: "forge/06-testing/README.md", IsTemplate: false},
		{SrcPath: "forge/forge/06-testing/bug-tracker.md", DstPath: "forge/06-testing/bug-tracker.md", IsTemplate: false},
		{SrcPath: "forge/forge/06-testing/security-review.md", DstPath: "forge/06-testing/security-review.md", IsTemplate: false},
		{SrcPath: "forge/forge/06-testing/test-plan.md", DstPath: "forge/06-testing/test-plan.md", IsTemplate: false},

		// 07-launch
		{SrcPath: "forge/forge/07-launch/README.md", DstPath: "forge/07-launch/README.md", IsTemplate: false},
		{SrcPath: "forge/forge/07-launch/deployment-plan.md", DstPath: "forge/07-launch/deployment-plan.md", IsTemplate: false},
		{SrcPath: "forge/forge/07-launch/go-to-market.md", DstPath: "forge/07-launch/go-to-market.md", IsTemplate: false},
		{SrcPath: "forge/forge/07-launch/launch-checklist.md", DstPath: "forge/07-launch/launch-checklist.md", IsTemplate: false},

		// 08-post-launch
		{SrcPath: "forge/forge/08-post-launch/README.md", DstPath: "forge/08-post-launch/README.md", IsTemplate: false},
		{SrcPath: "forge/forge/08-post-launch/feedback-log.md", DstPath: "forge/08-post-launch/feedback-log.md", IsTemplate: false},
		{SrcPath: "forge/forge/08-post-launch/iteration-backlog.md", DstPath: "forge/08-post-launch/iteration-backlog.md", IsTemplate: false},
		{SrcPath: "forge/forge/08-post-launch/metrics.md", DstPath: "forge/08-post-launch/metrics.md", IsTemplate: false},
	}

	if k.useBeads {
		files = append(files, TemplateFile{
			SrcPath: "beads/BEADS.md.tmpl", DstPath: "BEADS.md", IsTemplate: false,
		})
	}

	return files
}

// FS returns the embedded template filesystem.
func (k *ForgeKit) FS() fs.FS { return templates.FS }

// PostInstall optionally installs beads (bd CLI) if useBeads is enabled.
func (k *ForgeKit) PostInstall(ctx context.Context, projectDir string) error {
	if !k.useBeads {
		return nil
	}
	inst := k.BdInstaller
	if inst == nil {
		inst = InstallerFunc(defaultBdInstall)
	}
	return inst.Install(ctx, projectDir)
}
