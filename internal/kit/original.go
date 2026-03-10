package kit

import (
	"context"
	"io/fs"

	"github.com/jtieri/mold/templates"
)

// OriginalKit scaffolds a project using the standard Claude Code workflow
// with markdown-based TODO tracking.
type OriginalKit struct{}

func init() {
	Register(&OriginalKit{})
}

// Name returns "original".
func (k *OriginalKit) Name() string { return "original" }

// Description returns a human-readable description.
func (k *OriginalKit) Description() string {
	return "Standard Claude Code workflow with markdown TODO tracking"
}

// Files returns the template files for the original kit.
func (k *OriginalKit) Files() []TemplateFile {
	return []TemplateFile{
		{SrcPath: "original/CLAUDE.md.tmpl", DstPath: "CLAUDE.md", IsTemplate: true},
		{SrcPath: "original/ARCHITECTURE.md.tmpl", DstPath: "ARCHITECTURE.md", IsTemplate: true},
		{SrcPath: "original/settings.json.tmpl", DstPath: ".claude/settings.json", IsTemplate: true},
		{SrcPath: "original/TODO.md.tmpl", DstPath: "docs/TODO.md", IsTemplate: true},
		{SrcPath: "original/.repomixignore.tmpl", DstPath: ".repomixignore", IsTemplate: true},
		{SrcPath: "original/repomix.config.json.tmpl", DstPath: "repomix.config.json", IsTemplate: false},
		{SrcPath: "original/commands/review.md.tmpl", DstPath: ".claude/commands/review.md", IsTemplate: false},
		{SrcPath: "original/commands/test.md.tmpl", DstPath: ".claude/commands/test.md", IsTemplate: true},
		{SrcPath: "original/commands/doc.md.tmpl", DstPath: ".claude/commands/doc.md", IsTemplate: false},
		{SrcPath: "original/commands/refactor.md.tmpl", DstPath: ".claude/commands/refactor.md", IsTemplate: false},
		{SrcPath: "original/.github/workflows/ai-review.yml.tmpl", DstPath: ".github/workflows/ai-review.yml", IsTemplate: true},
	}
}

// FS returns the embedded template filesystem.
func (k *OriginalKit) FS() fs.FS { return templates.FS }

// PostInstall is a no-op for the original kit.
func (k *OriginalKit) PostInstall(_ context.Context, _ string) error { return nil }
