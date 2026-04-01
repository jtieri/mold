package scaffold

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/jtieri/mold/internal/kit" // register kits via init()
)

// --- ToolFiles function ---

func TestToolFilesClaudeOnlyReturnsNil(t *testing.T) {
	files := ToolFiles([]string{"claude"})
	if files != nil {
		t.Errorf("ToolFiles([claude]) = %v, want nil", files)
	}
}

func TestToolFilesNilReturnsNil(t *testing.T) {
	files := ToolFiles(nil)
	if files != nil {
		t.Errorf("ToolFiles(nil) = %v, want nil", files)
	}
}

func TestToolFilesEmptyReturnsNil(t *testing.T) {
	files := ToolFiles([]string{})
	if files != nil {
		t.Errorf("ToolFiles([]) = %v, want nil", files)
	}
}

func TestToolFilesCursor(t *testing.T) {
	files := ToolFiles([]string{"cursor"})
	if len(files) != 1 {
		t.Fatalf("ToolFiles([cursor]) returned %d files, want 1", len(files))
	}
	if files[0].DstPath != ".cursorrules" {
		t.Errorf("got DstPath %q, want .cursorrules", files[0].DstPath)
	}
	if !files[0].IsTemplate {
		t.Error("expected .cursorrules to be a template")
	}
}

func TestToolFilesCopilot(t *testing.T) {
	files := ToolFiles([]string{"copilot"})
	if len(files) != 1 {
		t.Fatalf("ToolFiles([copilot]) returned %d files, want 1", len(files))
	}
	if files[0].DstPath != ".github/copilot-instructions.md" {
		t.Errorf("got DstPath %q, want .github/copilot-instructions.md", files[0].DstPath)
	}
}

func TestToolFilesAider(t *testing.T) {
	files := ToolFiles([]string{"aider"})
	if len(files) != 2 {
		t.Fatalf("ToolFiles([aider]) returned %d files, want 2", len(files))
	}
	dstPaths := make(map[string]bool)
	for _, f := range files {
		dstPaths[f.DstPath] = true
	}
	if !dstPaths[".aider.conf.yml"] {
		t.Error("missing .aider.conf.yml")
	}
	if !dstPaths[".aiderignore"] {
		t.Error("missing .aiderignore")
	}
}

func TestToolFilesCodex(t *testing.T) {
	files := ToolFiles([]string{"codex"})
	if len(files) != 1 {
		t.Fatalf("ToolFiles([codex]) returned %d files, want 1", len(files))
	}
	if files[0].DstPath != "AGENTS.md" {
		t.Errorf("got DstPath %q, want AGENTS.md", files[0].DstPath)
	}
}

func TestToolFilesCline(t *testing.T) {
	files := ToolFiles([]string{"cline"})
	if len(files) != 1 {
		t.Fatalf("ToolFiles([cline]) returned %d files, want 1", len(files))
	}
	if files[0].DstPath != ".clinerules" {
		t.Errorf("got DstPath %q, want .clinerules", files[0].DstPath)
	}
}

func TestToolFilesWindsurf(t *testing.T) {
	files := ToolFiles([]string{"windsurf"})
	if len(files) != 1 {
		t.Fatalf("ToolFiles([windsurf]) returned %d files, want 1", len(files))
	}
	if files[0].DstPath != ".windsurfrules" {
		t.Errorf("got DstPath %q, want .windsurfrules", files[0].DstPath)
	}
}

func TestToolFilesGemini(t *testing.T) {
	files := ToolFiles([]string{"gemini"})
	if len(files) != 1 {
		t.Fatalf("ToolFiles([gemini]) returned %d files, want 1", len(files))
	}
	if files[0].DstPath != "GEMINI.md" {
		t.Errorf("got DstPath %q, want GEMINI.md", files[0].DstPath)
	}
}

func TestToolFilesMultiple(t *testing.T) {
	files := ToolFiles([]string{"cursor", "copilot"})
	if len(files) != 2 {
		t.Fatalf("ToolFiles([cursor,copilot]) returned %d files, want 2", len(files))
	}
	dstPaths := make(map[string]bool)
	for _, f := range files {
		dstPaths[f.DstPath] = true
	}
	if !dstPaths[".cursorrules"] {
		t.Error("missing .cursorrules")
	}
	if !dstPaths[".github/copilot-instructions.md"] {
		t.Error("missing .github/copilot-instructions.md")
	}
}

func TestToolFilesAll(t *testing.T) {
	files := ToolFiles([]string{"all"})
	// codex(1) + cursor(1) + cline(1) + windsurf(1) + copilot(1) + aider(2) + gemini(1) = 8
	if len(files) != 8 {
		t.Fatalf("ToolFiles([all]) returned %d files, want 8", len(files))
	}
	dstPaths := make(map[string]bool)
	for _, f := range files {
		dstPaths[f.DstPath] = true
	}
	expected := []string{
		"AGENTS.md",
		".cursorrules",
		".clinerules",
		".windsurfrules",
		".github/copilot-instructions.md",
		".aider.conf.yml",
		".aiderignore",
		"GEMINI.md",
	}
	for _, want := range expected {
		if !dstPaths[want] {
			t.Errorf("ToolFiles([all]) missing %q", want)
		}
	}
}

func TestToolFilesAllSkipsClaude(t *testing.T) {
	files := ToolFiles([]string{"all"})
	for _, f := range files {
		if f.DstPath == "CLAUDE.md" || strings.Contains(f.DstPath, "settings.json") {
			t.Errorf("ToolFiles([all]) should not include claude file %q", f.DstPath)
		}
	}
}

func TestToolFilesDeduplicates(t *testing.T) {
	files := ToolFiles([]string{"cursor", "cursor"})
	if len(files) != 1 {
		t.Errorf("ToolFiles([cursor,cursor]) returned %d files, want 1 (deduped)", len(files))
	}
}

// --- End-to-end: scaffolding with tools ---

func TestRunWithToolsCursor(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cursor-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("cursor-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
		WithTools([]string{"claude", "cursor"}),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// Kit files (claude) always present
	fileExists(t, filepath.Join(dir, "CLAUDE.md"))
	fileExists(t, filepath.Join(dir, ".claude", "settings.json"))

	// Cursor tool file
	fileExists(t, filepath.Join(dir, ".cursorrules"))

	content := readFile(t, filepath.Join(dir, ".cursorrules"))
	if !strings.Contains(content, "cursor-project") {
		t.Error(".cursorrules missing project name")
	}
	if !strings.Contains(content, "Go") {
		t.Error(".cursorrules missing Go stack info")
	}
}

func TestRunWithToolsCopilot(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "copilot-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("copilot-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("rust"),
		WithGitInit(false),
		WithTools([]string{"claude", "copilot"}),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	fileExists(t, filepath.Join(dir, ".github", "copilot-instructions.md"))

	content := readFile(t, filepath.Join(dir, ".github", "copilot-instructions.md"))
	if !strings.Contains(content, "copilot-project") {
		t.Error("copilot-instructions.md missing project name")
	}
	if !strings.Contains(content, "Rust") {
		t.Error("copilot-instructions.md missing Rust stack info")
	}
}

func TestRunWithToolsAider(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "aider-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("aider-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("next"),
		WithGitInit(false),
		WithTools([]string{"claude", "aider"}),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	fileExists(t, filepath.Join(dir, ".aider.conf.yml"))
	fileExists(t, filepath.Join(dir, ".aiderignore"))

	conf := readFile(t, filepath.Join(dir, ".aider.conf.yml"))
	if !strings.Contains(conf, "aider-project") {
		t.Error(".aider.conf.yml missing project name")
	}
	if !strings.Contains(conf, "npm run lint") {
		t.Error(".aider.conf.yml missing next.js lint command")
	}

	ignore := readFile(t, filepath.Join(dir, ".aiderignore"))
	if !strings.Contains(ignore, "node_modules") {
		t.Error(".aiderignore missing node_modules")
	}
}

func TestRunWithToolsAll(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "all-tools-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("all-tools-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
		WithTools([]string{"all"}),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// Claude kit files always present
	fileExists(t, filepath.Join(dir, "CLAUDE.md"))
	fileExists(t, filepath.Join(dir, ".claude", "settings.json"))

	// All tool files
	fileExists(t, filepath.Join(dir, "AGENTS.md"))
	fileExists(t, filepath.Join(dir, ".cursorrules"))
	fileExists(t, filepath.Join(dir, ".clinerules"))
	fileExists(t, filepath.Join(dir, ".windsurfrules"))
	fileExists(t, filepath.Join(dir, ".github", "copilot-instructions.md"))
	fileExists(t, filepath.Join(dir, ".aider.conf.yml"))
	fileExists(t, filepath.Join(dir, ".aiderignore"))
	fileExists(t, filepath.Join(dir, "GEMINI.md"))
}

func TestRunWithToolsMultiple(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "multi-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("multi-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
		WithTools([]string{"cursor", "copilot"}),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	fileExists(t, filepath.Join(dir, ".cursorrules"))
	fileExists(t, filepath.Join(dir, ".github", "copilot-instructions.md"))

	// Other tool files should NOT exist
	fileNotExists(t, filepath.Join(dir, "AGENTS.md"))
	fileNotExists(t, filepath.Join(dir, ".clinerules"))
	fileNotExists(t, filepath.Join(dir, ".windsurfrules"))
	fileNotExists(t, filepath.Join(dir, ".aider.conf.yml"))
	fileNotExists(t, filepath.Join(dir, "GEMINI.md"))
}

func TestRunWithDefaultToolsNoExtraFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "default-tools-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("default-tools-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
		// Default tools: ["claude"] — no extra tool files
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// Kit files present
	fileExists(t, filepath.Join(dir, "CLAUDE.md"))

	// No extra tool files
	fileNotExists(t, filepath.Join(dir, "AGENTS.md"))
	fileNotExists(t, filepath.Join(dir, ".cursorrules"))
	fileNotExists(t, filepath.Join(dir, ".clinerules"))
	fileNotExists(t, filepath.Join(dir, ".windsurfrules"))
	fileNotExists(t, filepath.Join(dir, ".github", "copilot-instructions.md"))
	fileNotExists(t, filepath.Join(dir, ".aider.conf.yml"))
	fileNotExists(t, filepath.Join(dir, ".aiderignore"))
	fileNotExists(t, filepath.Join(dir, "GEMINI.md"))
}

func TestToolTemplateRenderingAllStacks(t *testing.T) {
	stacks := []string{"go", "rust", "next", "bare"}
	tools := []string{"all"}

	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "render-"+stack)
			k := mustGetKit(t, "original")

			err := Run(context.Background(),
				WithKit(k),
				WithProjectName("render-"+stack),
				WithProjectDir(dir),
				WithAuthor("testauthor"),
				WithTechStack(stack),
				WithGitInit(false),
				WithTools(tools),
			)
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			// Verify all tool files rendered without template errors
			toolFileChecks := map[string]string{
				"AGENTS.md":                       "render-" + stack,
				".cursorrules":                    "render-" + stack,
				".clinerules":                     "render-" + stack,
				".windsurfrules":                  "render-" + stack,
				".github/copilot-instructions.md": "render-" + stack,
				".aider.conf.yml":                 "render-" + stack,
				".aiderignore":                    "render-" + stack,
				"GEMINI.md":                       "render-" + stack,
			}
			for file, wantContent := range toolFileChecks {
				content := readFile(t, filepath.Join(dir, file))
				if !strings.Contains(content, wantContent) {
					t.Errorf("%s missing project name %q for stack %s", file, wantContent, stack)
				}
			}
		})
	}
}

func TestCodexTemplateIncludesForgeWorkflowForForgeKit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "forge-codex")
	k := mustGetKit(t, "forge")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("forge-codex"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
		WithTools([]string{"codex"}),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, "AGENTS.md"))
	for _, want := range []string{
		"## Forge Workflow",
		"forge/FORGE.md",
		"forge/01-ideation/ideas.md",
		"forge/02-research/market-analysis.md",
		"How To Work Without Slash Commands",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("AGENTS.md missing forge codex guidance %q", want)
		}
	}
}

func TestCodexTemplateOmitsForgeWorkflowForOriginalKit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "original-codex")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("original-codex"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
		WithTools([]string{"codex"}),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, "AGENTS.md"))
	for _, forbidden := range []string{
		"## Forge Workflow",
		"forge/FORGE.md",
		"How To Work Without Slash Commands",
	} {
		if strings.Contains(content, forbidden) {
			t.Errorf("AGENTS.md unexpectedly contained forge-only guidance %q", forbidden)
		}
	}
}

func TestDryRunIncludesToolFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "dryrun-tools")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("dryrun-tools"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
		WithTools([]string{"cursor", "copilot"}),
		WithDryRun(true),
	)
	if err != nil {
		t.Fatalf("Run() with DryRun error = %v", err)
	}

	// Directory should NOT be created
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("dry run should not create project directory, but %s exists", dir)
	}
}
