package scaffold

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jtieri/mold/internal/kit"
	_ "github.com/jtieri/mold/internal/kit" // register kits via init()
)

// helpers

func mustGetKit(t *testing.T, name string) kit.Kit {
	t.Helper()
	k, err := kit.Get(name)
	if err != nil {
		t.Fatalf("kit.Get(%q): %v", name, err)
	}
	// For beads kit in tests, swap in NoopInstaller to avoid network calls.
	if bk, ok := k.(*kit.BeadsKit); ok {
		testKit := *bk // shallow copy
		testKit.BdInstaller = kit.NoopInstaller
		return &testKit
	}
	return k
}

func fileExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Errorf("expected file %s to exist", path)
	}
}

func fileNotExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err == nil {
		t.Errorf("expected file %s to NOT exist", path)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(b)
}

// --- Error cases ---

func TestRunErrorNoKit(t *testing.T) {
	dir := t.TempDir()
	err := Run(context.Background(),
		WithProjectDir(dir),
		WithProjectName("test"),
	)
	if err == nil {
		t.Fatal("expected error when no kit specified")
	}
	if !strings.Contains(err.Error(), "no kit specified") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRunErrorNoProjectDir(t *testing.T) {
	k := mustGetKit(t, "original")
	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("test"),
	)
	if err == nil {
		t.Fatal("expected error when no project directory specified")
	}
	if !strings.Contains(err.Error(), "no project directory") {
		t.Errorf("unexpected error: %v", err)
	}
}

// --- Original kit scaffolding ---

func TestRunOriginalKit(t *testing.T) {
	stacks := []string{"go", "rust", "next", "bare"}

	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "myproject")
			k := mustGetKit(t, "original")

			err := Run(context.Background(),
				WithKit(k),
				WithProjectName("myproject"),
				WithProjectDir(dir),
				WithAuthor("janedoe"),
				WithDescription("A test project"),
				WithTechStack(stack),
				WithGitInit(false),
				WithTools([]string{"claude"}),
			)
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			// Verify expected files exist
			fileExists(t, filepath.Join(dir, "CLAUDE.md"))
			fileExists(t, filepath.Join(dir, "ARCHITECTURE.md"))
			fileExists(t, filepath.Join(dir, ".claude", "settings.json"))
			fileExists(t, filepath.Join(dir, "docs", "TODO.md"))
		})
	}
}

func TestRunOriginalKitCLAUDEContent(t *testing.T) {
	tests := []struct {
		stack    string
		contains []string
	}{
		{"go", []string{"myproject", "go build", "go test", "Uber Go Style Guide"}},
		{"rust", []string{"myproject", "cargo build", "rustfmt"}},
		{"next", []string{"myproject", "npm run dev", "PascalCase"}},
		{"bare", []string{"myproject", "Define your stack here"}},
	}

	for _, tt := range tests {
		t.Run(tt.stack, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "myproject")
			k := mustGetKit(t, "original")

			err := Run(context.Background(),
				WithKit(k),
				WithProjectName("myproject"),
				WithProjectDir(dir),
				WithAuthor("janedoe"),
				WithDescription("A test project"),
				WithTechStack(tt.stack),
				WithGitInit(false),
			)
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			content := readFile(t, filepath.Join(dir, "CLAUDE.md"))
			for _, want := range tt.contains {
				if !strings.Contains(content, want) {
					t.Errorf("CLAUDE.md for stack %q missing %q", tt.stack, want)
				}
			}
		})
	}
}

func TestRunOriginalKitSettingsJSON(t *testing.T) {
	tests := []struct {
		stack    string
		contains string
	}{
		{"go", "go build"},
		{"rust", "cargo"},
		{"next", "npm run"},
		{"bare", "make"},
	}

	for _, tt := range tests {
		t.Run(tt.stack, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "myproject")
			k := mustGetKit(t, "original")

			err := Run(context.Background(),
				WithKit(k),
				WithProjectName("myproject"),
				WithProjectDir(dir),
				WithAuthor("janedoe"),
				WithTechStack(tt.stack),
				WithGitInit(false),
			)
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			settingsPath := filepath.Join(dir, ".claude", "settings.json")
			raw := readFile(t, settingsPath)

			// Must be valid JSON
			var parsed map[string]interface{}
			if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
				t.Fatalf("settings.json is not valid JSON: %v", err)
			}

			if !strings.Contains(raw, tt.contains) {
				t.Errorf("settings.json for stack %q missing %q", tt.stack, tt.contains)
			}
		})
	}
}

func TestRunOriginalKitTODO(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "myproject")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("myproject"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithDescription("A test project"),
		WithTechStack("go"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	todo := readFile(t, filepath.Join(dir, "docs", "TODO.md"))
	// Should be valid markdown with headings
	if !strings.Contains(todo, "# Project TODO") {
		t.Error("TODO.md missing main heading")
	}
	if !strings.Contains(todo, "## Active") {
		t.Error("TODO.md missing Active section")
	}
	if !strings.Contains(todo, "## Done") {
		t.Error("TODO.md missing Done section")
	}
	// Should contain the scaffold date
	now := time.Now()
	if !strings.Contains(todo, now.Format("2006-01-02")) {
		t.Error("TODO.md missing scaffold date")
	}
}

// --- AI Review workflow ---

func TestRunOriginalKitAIReviewWorkflow(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "myproject")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("myproject"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithTechStack("go"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	workflowPath := filepath.Join(dir, ".github", "workflows", "ai-review.yml")
	fileExists(t, workflowPath)

	content := readFile(t, workflowPath)
	if !strings.Contains(content, "anthropics/claude-code-action@beta") {
		t.Error("ai-review.yml missing claude-code-action reference")
	}
	if !strings.Contains(content, "${{ secrets.ANTHROPIC_API_KEY }}") {
		t.Error("ai-review.yml has incorrect secrets reference")
	}
}

func TestRunBeadsKitAIReviewWorkflow(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "myproject")
	k := mustGetKit(t, "beads")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("myproject"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithTechStack("go"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	workflowPath := filepath.Join(dir, ".github", "workflows", "ai-review.yml")
	fileExists(t, workflowPath)

	content := readFile(t, workflowPath)
	if !strings.Contains(content, "anthropics/claude-code-action@beta") {
		t.Error("ai-review.yml missing claude-code-action reference")
	}
	if !strings.Contains(content, "${{ secrets.ANTHROPIC_API_KEY }}") {
		t.Error("ai-review.yml has incorrect secrets reference")
	}
}

// --- Repomix and MCP files ---

func TestRunOriginalKitRepomixFiles(t *testing.T) {
	stacks := []string{"go", "rust", "next", "bare"}
	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "myproject")
			k := mustGetKit(t, "original")

			err := Run(context.Background(),
				WithKit(k),
				WithProjectName("myproject"),
				WithProjectDir(dir),
				WithAuthor("janedoe"),
				WithTechStack(stack),
				WithGitInit(false),
			)
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			// .repomixignore should exist
			fileExists(t, filepath.Join(dir, ".repomixignore"))

			// repomix.config.json should exist and be valid JSON
			configPath := filepath.Join(dir, "repomix.config.json")
			fileExists(t, configPath)
			raw := readFile(t, configPath)
			var parsed map[string]interface{}
			if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
				t.Fatalf("repomix.config.json is not valid JSON: %v", err)
			}

			// .repomixignore should contain common patterns
			ignore := readFile(t, filepath.Join(dir, ".repomixignore"))
			if !strings.Contains(ignore, "node_modules/") {
				t.Error(".repomixignore missing node_modules/")
			}
			if !strings.Contains(ignore, ".git/") {
				t.Error(".repomixignore missing .git/")
			}
		})
	}
}

func TestRunOriginalKitSettingsJSONMCPServers(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "myproject")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("myproject"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithTechStack("go"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	raw := readFile(t, filepath.Join(dir, ".claude", "settings.json"))
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatalf("settings.json is not valid JSON: %v", err)
	}

	mcpServers, ok := parsed["mcpServers"].(map[string]interface{})
	if !ok {
		t.Fatal("settings.json missing mcpServers object")
	}
	if _, ok := mcpServers["context7"]; !ok {
		t.Error("settings.json mcpServers missing context7")
	}
}

func TestRunRepomixIgnoreStackSpecific(t *testing.T) {
	tests := []struct {
		stack       string
		mustContain string
		mustNotHave string
	}{
		{"go", "*.exe", "*.rlib"},
		{"rust", "*.rlib", "*.exe"},
		{"next", ".vercel/", "*.exe"},
		{"bare", "node_modules/", "*.exe"},
	}
	for _, tt := range tests {
		t.Run(tt.stack, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "myproject")
			k := mustGetKit(t, "original")

			err := Run(context.Background(),
				WithKit(k),
				WithProjectName("myproject"),
				WithProjectDir(dir),
				WithAuthor("janedoe"),
				WithTechStack(tt.stack),
				WithGitInit(false),
			)
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			ignore := readFile(t, filepath.Join(dir, ".repomixignore"))
			if !strings.Contains(ignore, tt.mustContain) {
				t.Errorf(".repomixignore for %s missing %q", tt.stack, tt.mustContain)
			}
			if strings.Contains(ignore, tt.mustNotHave) {
				t.Errorf(".repomixignore for %s should not contain %q", tt.stack, tt.mustNotHave)
			}
		})
	}
}

// --- Beads kit scaffolding ---

func TestRunBeadsKit(t *testing.T) {
	stacks := []string{"go", "rust", "next", "bare"}

	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "myproject")
			k := mustGetKit(t, "beads")

			err := Run(context.Background(),
				WithKit(k),
				WithProjectName("myproject"),
				WithProjectDir(dir),
				WithAuthor("janedoe"),
				WithDescription("A beads project"),
				WithTechStack(stack),
				WithGitInit(false),
				WithUseBeads(true),
			)
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			// Verify expected files
			fileExists(t, filepath.Join(dir, "CLAUDE.md"))
			fileExists(t, filepath.Join(dir, "ARCHITECTURE.md"))
			fileExists(t, filepath.Join(dir, ".claude", "settings.json"))

			// Beads should NOT have TODO.md
			fileNotExists(t, filepath.Join(dir, "docs", "TODO.md"))

			// Beads slash commands directory and files
			cmdsDir := filepath.Join(dir, ".claude", "commands")
			fileExists(t, filepath.Join(cmdsDir, "feature.md"))
			fileExists(t, filepath.Join(cmdsDir, "review.md"))
			fileExists(t, filepath.Join(cmdsDir, "fix.md"))
			fileExists(t, filepath.Join(cmdsDir, "session-start.md"))
			fileExists(t, filepath.Join(cmdsDir, "session-end.md"))
		})
	}
}

func TestRunBeadsKitCLAUDEContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "myproject")
	k := mustGetKit(t, "beads")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("myproject"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithDescription("A beads project"),
		WithTechStack("go"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, "CLAUDE.md"))
	if !strings.Contains(content, "myproject") {
		t.Error("CLAUDE.md missing project name")
	}
	if !strings.Contains(content, "Beads") {
		t.Error("CLAUDE.md missing Beads section")
	}
	if !strings.Contains(content, "bd ready") {
		t.Error("CLAUDE.md missing bd ready command")
	}
	if strings.Contains(content, "TODO.md") {
		t.Error("beads CLAUDE.md should not reference TODO.md")
	}
}

func TestRunBeadsKitSettingsJSON(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "myproject")
	k := mustGetKit(t, "beads")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("myproject"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithTechStack("go"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	raw := readFile(t, filepath.Join(dir, ".claude", "settings.json"))

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatalf("beads settings.json is not valid JSON: %v", err)
	}

	if !strings.Contains(raw, "bd") {
		t.Error("beads settings.json missing bd permission")
	}
}

func TestRunBeadsKitRepomixFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "myproject")
	k := mustGetKit(t, "beads")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("myproject"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithTechStack("go"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	fileExists(t, filepath.Join(dir, ".repomixignore"))
	fileExists(t, filepath.Join(dir, "repomix.config.json"))

	// Verify repomix.config.json is valid JSON
	raw := readFile(t, filepath.Join(dir, "repomix.config.json"))
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatalf("repomix.config.json is not valid JSON: %v", err)
	}
}

func TestRunBeadsKitSettingsJSONMCPServers(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "myproject")
	k := mustGetKit(t, "beads")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("myproject"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithTechStack("go"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	raw := readFile(t, filepath.Join(dir, ".claude", "settings.json"))
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		t.Fatalf("settings.json is not valid JSON: %v", err)
	}

	mcpServers, ok := parsed["mcpServers"].(map[string]interface{})
	if !ok {
		t.Fatal("beads settings.json missing mcpServers object")
	}
	if _, ok := mcpServers["context7"]; !ok {
		t.Error("beads settings.json mcpServers missing context7")
	}
}

func TestRunBeadsCommandsContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "myproject")
	k := mustGetKit(t, "beads")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("myproject"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithTechStack("go"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	cmdsDir := filepath.Join(dir, ".claude", "commands")
	commands := []string{"feature.md", "review.md", "fix.md", "session-start.md", "session-end.md"}

	for _, cmd := range commands {
		t.Run(cmd, func(t *testing.T) {
			content := readFile(t, filepath.Join(cmdsDir, cmd))
			if len(content) == 0 {
				t.Errorf("command file %s is empty", cmd)
			}
		})
	}
}

// --- DryRun option ---

func TestRunDryRunOriginal(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "dryrun-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("dryrun-project"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithTechStack("go"),
		WithGitInit(false),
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

func TestRunDryRunBeads(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "dryrun-beads")
	k := mustGetKit(t, "beads")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("dryrun-beads"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithTechStack("rust"),
		WithGitInit(false),
		WithDryRun(true),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() with DryRun error = %v", err)
	}

	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("dry run should not create project directory, but %s exists", dir)
	}
}

// --- WithGitInit(false) ---

func TestRunWithoutGitInit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "no-git")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("no-git"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithTechStack("go"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// .git directory should not exist
	fileNotExists(t, filepath.Join(dir, ".git"))

	// But project files should still be there
	fileExists(t, filepath.Join(dir, "CLAUDE.md"))
}

// --- Template data population ---

func TestRunTemplateDataPopulated(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data-check")
	k := mustGetKit(t, "original")

	now := time.Now()
	expectedDate := now.Format("2006-01-02")
	expectedYear := now.Format("2006")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("data-check"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithDescription("My description"),
		WithTechStack("go"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	claude := readFile(t, filepath.Join(dir, "CLAUDE.md"))

	checks := map[string]string{
		"project name": "data-check",
		"date":         expectedDate,
	}
	// Year may appear in the date string already, but verify it's present
	_ = expectedYear
	for label, want := range checks {
		if !strings.Contains(claude, want) {
			t.Errorf("CLAUDE.md missing %s %q", label, want)
		}
	}
}

// --- Forge kit scaffolding ---

func TestScaffoldForgeKitBare(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "test-forge")
	fk := &kit.ForgeKit{BdInstaller: kit.NoopInstaller}

	err := Run(context.Background(),
		WithKit(fk),
		WithProjectName("test-forge"),
		WithProjectDir(dir),
		WithAuthor("testuser"),
		WithTechStack("bare"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// Verify key files exist
	fileExists(t, filepath.Join(dir, "CLAUDE.md"))
	fileExists(t, filepath.Join(dir, "ARCHITECTURE.md"))
	fileExists(t, filepath.Join(dir, "FORGE-GUIDE.md"))
	fileExists(t, filepath.Join(dir, "forge", "FORGE.md"))
	fileExists(t, filepath.Join(dir, ".claude", "commands", "ideate.md"))
	fileExists(t, filepath.Join(dir, ".claude", "commands", "develop.md"))
	fileExists(t, filepath.Join(dir, "forge", "01-ideation", "README.md"))
	fileExists(t, filepath.Join(dir, "forge", "08-post-launch", "README.md"))
	fileExists(t, filepath.Join(dir, "forge", "08-post-launch", "metrics.md"))
	fileExists(t, filepath.Join(dir, ".mold.toml"))

	// Verify .mold.toml contains kit = "forge"
	moldToml := readFile(t, filepath.Join(dir, ".mold.toml"))
	if !strings.Contains(moldToml, `kit = "forge"`) {
		t.Error(".mold.toml missing kit = \"forge\"")
	}

	// Verify CLAUDE.md contains beads content (UseBeads=true)
	content := readFile(t, filepath.Join(dir, "CLAUDE.md"))
	if !strings.Contains(content, "Beads") {
		t.Error("CLAUDE.md missing Beads reference with UseBeads=true")
	}
	if !strings.Contains(content, "bd") {
		t.Error("CLAUDE.md missing bd command reference with UseBeads=true")
	}
}

func TestScaffoldForgeKitNoBeads(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "test-forge-nobeads")
	failInstaller := kit.InstallerFunc(func(_ context.Context, _ string) error {
		t.Fatal("BdInstaller should not be called when UseBeads=false")
		return nil
	})
	fk := &kit.ForgeKit{BdInstaller: failInstaller}
	fk.SetUseBeads(false)

	err := Run(context.Background(),
		WithKit(fk),
		WithProjectName("test-forge-nobeads"),
		WithProjectDir(dir),
		WithAuthor("testuser"),
		WithTechStack("bare"),
		WithGitInit(false),
		WithUseBeads(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// Verify CLAUDE.md does NOT contain beads instructions
	claude := readFile(t, filepath.Join(dir, "CLAUDE.md"))
	if strings.Contains(claude, "bd ready") {
		t.Error("CLAUDE.md should not contain 'bd ready' with UseBeads=false")
	}
	if strings.Contains(claude, "bd create") {
		t.Error("CLAUDE.md should not contain 'bd create' with UseBeads=false")
	}
	// Should contain markdown tracking text instead
	if !strings.Contains(claude, "tracks issues in markdown") {
		t.Error("CLAUDE.md should contain markdown tracking text with UseBeads=false")
	}

	// Verify develop.md does NOT contain bd create
	develop := readFile(t, filepath.Join(dir, ".claude", "commands", "develop.md"))
	if strings.Contains(develop, "bd create") {
		t.Error("develop.md should not contain 'bd create' with UseBeads=false")
	}

	// Verify session-start.md does NOT contain bd ready
	sessionStart := readFile(t, filepath.Join(dir, ".claude", "commands", "session-start.md"))
	if strings.Contains(sessionStart, "bd ready") {
		t.Error("session-start.md should not contain 'bd ready' with UseBeads=false")
	}

	// Verify FORGE-GUIDE.md does NOT contain Beads Integration
	forgeGuide := readFile(t, filepath.Join(dir, "FORGE-GUIDE.md"))
	if strings.Contains(forgeGuide, "Beads Integration") {
		t.Error("FORGE-GUIDE.md should not contain 'Beads Integration' with UseBeads=false")
	}
}

func TestScaffoldForgeKitWithGoStack(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "forge-go")
	fk := &kit.ForgeKit{BdInstaller: kit.NoopInstaller}

	err := Run(context.Background(),
		WithKit(fk),
		WithProjectName("forge-go"),
		WithProjectDir(dir),
		WithAuthor("testuser"),
		WithTechStack("go"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// Forge files exist
	fileExists(t, filepath.Join(dir, "CLAUDE.md"))
	fileExists(t, filepath.Join(dir, "forge", "FORGE.md"))
	fileExists(t, filepath.Join(dir, ".claude", "commands", "develop.md"))

	// Go stack files exist
	fileExists(t, filepath.Join(dir, "go.mod"))
	fileExists(t, filepath.Join(dir, "main.go"))

	// Verify template rendering — project name appears in rendered output
	claude := readFile(t, filepath.Join(dir, "CLAUDE.md"))
	if !strings.Contains(claude, "forge-go") {
		t.Error("CLAUDE.md missing project name 'forge-go'")
	}
}

func TestScaffoldForgeKitWithBeads(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "forge-beads")
	fk := &kit.ForgeKit{BdInstaller: kit.NoopInstaller}
	fk.SetUseBeads(true)

	err := Run(context.Background(),
		WithKit(fk),
		WithProjectName("forge-beads"),
		WithProjectDir(dir),
		WithAuthor("testuser"),
		WithTechStack("bare"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// CLAUDE.md should contain beads references
	claude := readFile(t, filepath.Join(dir, "CLAUDE.md"))
	if !strings.Contains(claude, "Beads") && !strings.Contains(claude, "bd") {
		t.Error("CLAUDE.md missing Beads/bd references with UseBeads=true")
	}
	if !strings.Contains(claude, "bd create") {
		t.Error("CLAUDE.md missing 'bd create' with UseBeads=true")
	}
	if !strings.Contains(claude, "bd close") {
		t.Error("CLAUDE.md missing 'bd close' with UseBeads=true")
	}

	// develop.md should contain bd create or bd close
	develop := readFile(t, filepath.Join(dir, ".claude", "commands", "develop.md"))
	if !strings.Contains(develop, "bd create") && !strings.Contains(develop, "bd close") {
		t.Error("develop.md missing bd create/close with UseBeads=true")
	}

	// FORGE-GUIDE.md should contain Beads Integration
	forgeGuide := readFile(t, filepath.Join(dir, "FORGE-GUIDE.md"))
	if !strings.Contains(forgeGuide, "Beads Integration") {
		t.Error("FORGE-GUIDE.md missing 'Beads Integration' with UseBeads=true")
	}
}

func TestScaffoldForgeKitTemplateRendering(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "forge-render")
	fk := &kit.ForgeKit{BdInstaller: kit.NoopInstaller}

	now := time.Now()
	expectedDate := now.Format("2006-01-02")
	expectedYear := now.Format("2006")

	err := Run(context.Background(),
		WithKit(fk),
		WithProjectName("forge-render"),
		WithProjectDir(dir),
		WithAuthor("renderauthor"),
		WithTechStack("bare"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// FORGE.md contains project name
	forge := readFile(t, filepath.Join(dir, "forge", "FORGE.md"))
	if !strings.Contains(forge, "forge-render") {
		t.Error("FORGE.md missing project name")
	}

	// CLAUDE.md contains project name and author
	claude := readFile(t, filepath.Join(dir, "CLAUDE.md"))
	if !strings.Contains(claude, "forge-render") {
		t.Error("CLAUDE.md missing project name")
	}
	if !strings.Contains(claude, "renderauthor") {
		t.Error("CLAUDE.md missing author")
	}

	// Check Date is populated
	if !strings.Contains(claude, expectedDate) {
		t.Errorf("CLAUDE.md missing date %q", expectedDate)
	}
	// Year may appear in the date string; verify it's present
	_ = expectedYear

	// Verify no raw template syntax remains
	if strings.Contains(claude, "{{") {
		t.Error("CLAUDE.md contains raw '{{' template syntax — rendering incomplete")
	}

	// FORGE.md should not contain raw template syntax either
	if strings.Contains(forge, "{{") {
		t.Error("FORGE.md contains raw '{{' template syntax — rendering incomplete")
	}
}

func TestScaffoldForgeKitDryRun(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "forge-dryrun")
	fk := &kit.ForgeKit{BdInstaller: kit.NoopInstaller}

	err := Run(context.Background(),
		WithKit(fk),
		WithProjectName("forge-dryrun"),
		WithProjectDir(dir),
		WithAuthor("testuser"),
		WithTechStack("bare"),
		WithGitInit(false),
		WithDryRun(true),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() with DryRun error = %v", err)
	}

	// Directory should NOT be created
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("dry run should not create project directory, but %s exists", dir)
	}
}

func TestScaffoldForgeKitAllSlashCommands(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "forge-commands")
	fk := &kit.ForgeKit{BdInstaller: kit.NoopInstaller}

	err := Run(context.Background(),
		WithKit(fk),
		WithProjectName("forge-commands"),
		WithProjectDir(dir),
		WithAuthor("testuser"),
		WithTechStack("bare"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	cmdsDir := filepath.Join(dir, ".claude", "commands")
	commands := []string{
		"ideate.md",
		"research.md",
		"define.md",
		"design.md",
		"develop.md",
		"test.md",
		"launch.md",
		"iterate.md",
		"status.md",
		"delegate.md",
		"session-start.md",
		"session-end.md",
	}

	for _, cmd := range commands {
		t.Run(cmd, func(t *testing.T) {
			path := filepath.Join(cmdsDir, cmd)
			fileExists(t, path)
			content := readFile(t, path)
			if len(content) == 0 {
				t.Errorf("command file %s is empty", cmd)
			}
		})
	}
}

func TestScaffoldForgeKitAllStageArtifacts(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "forge-stages")
	fk := &kit.ForgeKit{BdInstaller: kit.NoopInstaller}

	err := Run(context.Background(),
		WithKit(fk),
		WithProjectName("forge-stages"),
		WithProjectDir(dir),
		WithAuthor("testuser"),
		WithTechStack("bare"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	stages := map[string][]string{
		"forge/01-ideation":          {"README.md", "ideas.md", "screening.md"},
		"forge/02-research":          {"README.md", "competitive-landscape.md", "market-analysis.md", "user-personas.md"},
		"forge/03-product-definition": {"README.md", "mvp-scope.md", "prd.md", "roadmap.md"},
		"forge/04-design":            {"README.md", "api-design.md", "architecture.md", "tech-stack.md", "wireframes.md"},
		"forge/05-development":       {"README.md", "changelog.md", "decisions.md", "sprint-backlog.md"},
		"forge/06-testing":           {"README.md", "bug-tracker.md", "security-review.md", "test-plan.md"},
		"forge/07-launch":            {"README.md", "deployment-plan.md", "go-to-market.md", "launch-checklist.md"},
		"forge/08-post-launch":       {"README.md", "feedback-log.md", "iteration-backlog.md", "metrics.md"},
	}

	for stage, files := range stages {
		for _, f := range files {
			t.Run(stage+"/"+f, func(t *testing.T) {
				path := filepath.Join(dir, stage, f)
				fileExists(t, path)
				content := readFile(t, path)
				if len(content) == 0 {
					t.Errorf("stage artifact %s/%s is empty", stage, f)
				}
			})
		}
	}
}

// --- Defaults ---

func TestRunDefaults(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "defaults-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("defaults-project"),
		WithProjectDir(dir),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// Default stack is "bare"
	claude := readFile(t, filepath.Join(dir, "CLAUDE.md"))
	if !strings.Contains(claude, "Define your stack here") {
		t.Error("expected default bare stack, but placeholder not found in CLAUDE.md")
	}

	// Files should still be created
	fileExists(t, filepath.Join(dir, ".claude", "settings.json"))
	fileExists(t, filepath.Join(dir, "docs", "TODO.md"))
}

// --- Kit x Stack matrix (table-driven) ---

func TestRunKitStackMatrix(t *testing.T) {
	kits := []string{"original", "beads"}
	stacks := []string{"go", "rust", "next", "bare"}

	for _, kitName := range kits {
		for _, stack := range stacks {
			t.Run(kitName+"/"+stack, func(t *testing.T) {
				dir := filepath.Join(t.TempDir(), "matrix")
				k := mustGetKit(t, kitName)

				err := Run(context.Background(),
					WithKit(k),
					WithProjectName("matrix-proj"),
					WithProjectDir(dir),
					WithAuthor("matrixauthor"),
					WithDescription("matrix test"),
					WithTechStack(stack),
					WithGitInit(false),
					WithUseBeads(kitName == "beads"),
				)
				if err != nil {
					t.Fatalf("Run(%s, %s) error = %v", kitName, stack, err)
				}

				// CLAUDE.md, ARCHITECTURE.md, and settings.json always exist
				fileExists(t, filepath.Join(dir, "CLAUDE.md"))
				fileExists(t, filepath.Join(dir, "ARCHITECTURE.md"))
				fileExists(t, filepath.Join(dir, ".claude", "settings.json"))

				// CLAUDE.md should reference the project
				claude := readFile(t, filepath.Join(dir, "CLAUDE.md"))
				if !strings.Contains(claude, "matrix-proj") {
					t.Error("CLAUDE.md missing project name")
				}

				// settings.json must be valid JSON
				raw := readFile(t, filepath.Join(dir, ".claude", "settings.json"))
				var parsed map[string]interface{}
				if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
					t.Fatalf("settings.json not valid JSON: %v", err)
				}

				// Kit-specific checks
				if kitName == "original" {
					fileExists(t, filepath.Join(dir, "docs", "TODO.md"))
				} else {
					fileExists(t, filepath.Join(dir, ".claude", "commands", "feature.md"))
				}
			})
		}
	}
}

// --- Functional options ---

func TestFunctionalOptions(t *testing.T) {
	o := &Options{}

	WithKit(&kit.OriginalKit{})(o)
	if o.Kit == nil || o.Kit.Name() != "original" {
		t.Error("WithKit did not set kit")
	}

	WithProjectName("foo")(o)
	if o.ProjectName != "foo" {
		t.Error("WithProjectName did not set name")
	}

	WithProjectDir("/tmp/bar")(o)
	if o.ProjectDir != "/tmp/bar" {
		t.Error("WithProjectDir did not set dir")
	}

	WithAuthor("alice")(o)
	if o.Author != "alice" {
		t.Error("WithAuthor did not set author")
	}

	WithDescription("desc")(o)
	if o.Description != "desc" {
		t.Error("WithDescription did not set description")
	}

	WithTechStack("rust")(o)
	if o.TechStack != "rust" {
		t.Error("WithTechStack did not set stack")
	}

	WithGitInit(true)(o)
	if !o.GitInit {
		t.Error("WithGitInit did not set git init")
	}

	WithTools([]string{"claude", "cursor"})(o)
	if len(o.Tools) != 2 {
		t.Error("WithTools did not set tools")
	}

	WithDryRun(true)(o)
	if !o.DryRun {
		t.Error("WithDryRun did not set dry run")
	}

	WithUseBeads(true)(o)
	if !o.UseBeads {
		t.Error("WithUseBeads did not set use beads")
	}
}

// --- Git init integration (only if git is available) ---

func TestRunWithGitInit(t *testing.T) {
	// Skip if git is not available
	if _, err := os.Stat("/usr/bin/git"); os.IsNotExist(err) {
		t.Skip("git not available, skipping git init test")
	}

	dir := filepath.Join(t.TempDir(), "git-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("git-project"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithTechStack("go"),
		WithGitInit(true),
	)
	if err != nil {
		t.Fatalf("Run() with git init error = %v", err)
	}

	// .git directory should exist
	fileExists(t, filepath.Join(dir, ".git"))
}

// --- ARCHITECTURE.md content ---

func TestRunOriginalKitArchitectureContent(t *testing.T) {
	tests := []struct {
		stack    string
		contains []string
	}{
		{"go", []string{"# Architecture:", "myproject", "cmd/", "internal/", "go.mod", "make build"}},
		{"rust", []string{"# Architecture:", "myproject", "main.rs", "Cargo.toml", "cargo build"}},
		{"next", []string{"# Architecture:", "myproject", "app/", "components/", "npm run dev"}},
		{"bare", []string{"# Architecture:", "myproject", "src/", "make build"}},
	}

	for _, tt := range tests {
		t.Run(tt.stack, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "myproject")
			k := mustGetKit(t, "original")

			err := Run(context.Background(),
				WithKit(k),
				WithProjectName("myproject"),
				WithProjectDir(dir),
				WithAuthor("janedoe"),
				WithDescription("A test project"),
				WithTechStack(tt.stack),
				WithGitInit(false),
			)
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			content := readFile(t, filepath.Join(dir, "ARCHITECTURE.md"))
			for _, want := range tt.contains {
				if !strings.Contains(content, want) {
					t.Errorf("ARCHITECTURE.md for stack %q missing %q", tt.stack, want)
				}
			}
		})
	}
}

func TestRunBeadsKitArchitectureContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "myproject")
	k := mustGetKit(t, "beads")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("myproject"),
		WithProjectDir(dir),
		WithAuthor("janedoe"),
		WithDescription("A beads project"),
		WithTechStack("go"),
		WithGitInit(false),
		WithUseBeads(true),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, "ARCHITECTURE.md"))
	sections := []string{
		"# Architecture: myproject",
		"## Overview",
		"## Directory Structure",
		"## Key Abstractions",
		"## Data Flow",
		"## Technology Decisions",
		"## Build & Deployment",
	}
	for _, section := range sections {
		if !strings.Contains(content, section) {
			t.Errorf("ARCHITECTURE.md missing section %q", section)
		}
	}
	if !strings.Contains(content, "A beads project") {
		t.Error("ARCHITECTURE.md missing project description")
	}
}
