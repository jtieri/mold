package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jtieri/mold/internal/config"
)

// resetNewFlags restores newFlags to zero values between tests.
func resetNewFlags() {
	newFlags.beads = false
	newFlags.kit = ""
	newFlags.stack = ""
	newFlags.path = ""
	newFlags.noGit = false
	newFlags.dryRun = false
	newFlags.here = false
	newFlags.tools = ""
	newFlags.interactive = false
	newFlags.noBeads = false
}

// setupConfigOverride points config at a temp dir and returns a cleanup func.
func setupConfigOverride(t *testing.T) {
	t.Helper()
	config.BaseDirOverride = t.TempDir()
	t.Cleanup(func() { config.BaseDirOverride = "" })
}

// --- splitTools unit tests ---

func TestSplitTools(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"comma separated", "cursor,copilot", []string{"cursor", "copilot"}},
		{"comma with whitespace", "cursor, copilot", []string{"cursor", "copilot"}},
		{"single tool", "claude", []string{"claude"}},
		{"empty input", "", nil},
		{"multiple tools", "claude,cursor,copilot", []string{"claude", "cursor", "copilot"}},
		{"trailing comma", "claude,cursor,", []string{"claude", "cursor"}},
		{"whitespace around all", " claude , cursor , copilot ", []string{"claude", "cursor", "copilot"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitTools(tt.input)
			if len(got) != len(tt.want) {
				t.Fatalf("splitTools(%q) len = %d, want %d", tt.input, len(got), len(tt.want))
			}
			for i, v := range got {
				if v != tt.want[i] {
					t.Errorf("splitTools(%q)[%d] = %q, want %q", tt.input, i, v, tt.want[i])
				}
			}
		})
	}
}

// --- newCmd structure tests ---

func TestNewCommandStructure(t *testing.T) {
	if newCmd.Use != "new [project-name]" {
		t.Errorf("newCmd.Use = %q, want %q", newCmd.Use, "new [project-name]")
	}
	if newCmd.Short == "" {
		t.Error("newCmd.Short is empty")
	}
	if newCmd.Long == "" {
		t.Error("newCmd.Long is empty")
	}
	if newCmd.RunE == nil {
		t.Error("newCmd.RunE is nil")
	}
}

func TestNewCommandFlags(t *testing.T) {
	flags := newCmd.Flags()

	tests := []struct {
		name    string
		flagFn func() bool // returns true if flag exists
	}{
		{"beads", func() bool { return flags.Lookup("beads") != nil }},
		{"kit", func() bool { return flags.Lookup("kit") != nil }},
		{"stack", func() bool { return flags.Lookup("stack") != nil }},
		{"path", func() bool { return flags.Lookup("path") != nil }},
		{"no-git", func() bool { return flags.Lookup("no-git") != nil }},
		{"dry-run", func() bool { return flags.Lookup("dry-run") != nil }},
		{"here", func() bool { return flags.Lookup("here") != nil }},
		{"tools", func() bool { return flags.Lookup("tools") != nil }},
		{"interactive", func() bool { return flags.Lookup("interactive") != nil }},
		{"no-beads", func() bool { return flags.Lookup("no-beads") != nil }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.flagFn() {
				t.Errorf("newCmd missing flag %q", tt.name)
			}
		})
	}
}

// --- newCmd argument validation ---

func TestNewCommandMissingProjectName(t *testing.T) {
	resetNewFlags()
	setupConfigOverride(t)

	rootCmd.SetArgs([]string{"new"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing project name, got nil")
	}
}

func TestNewCommandHereFlagSkipsNameRequirement(t *testing.T) {
	resetNewFlags()
	setupConfigOverride(t)

	// --here with --dry-run to avoid filesystem effects
	rootCmd.SetArgs([]string{"new", "--here", "--dry-run"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("new --here --dry-run should succeed, got error: %v", err)
	}
}

// --- newCmd execution tests ---

func TestNewCommandDryRun(t *testing.T) {
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	rootCmd.SetArgs([]string{"new", "test-project", "--dry-run", "--path", dir})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("new --dry-run error = %v", err)
	}

	// Verify no project directory was created.
	projectDir := filepath.Join(dir, "test-project")
	if _, err := os.Stat(projectDir); !os.IsNotExist(err) {
		t.Errorf("dry-run should not create directory %s", projectDir)
	}
}

func TestNewCommandCreatesProject(t *testing.T) {
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	rootCmd.SetArgs([]string{"new", "my-app", "--path", dir, "--no-git"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("new error = %v", err)
	}

	projectDir := filepath.Join(dir, "my-app")
	if _, err := os.Stat(projectDir); os.IsNotExist(err) {
		t.Fatal("project directory was not created")
	}

	// Check that CLAUDE.md exists.
	claudeMD := filepath.Join(projectDir, "CLAUDE.md")
	if _, err := os.Stat(claudeMD); os.IsNotExist(err) {
		t.Error("CLAUDE.md was not created")
	}
}

func TestNewCommandBeadsKit(t *testing.T) {
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	rootCmd.SetArgs([]string{"new", "beads-app", "--beads", "--path", dir, "--no-git"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("new --beads error = %v", err)
	}

	// Beads kit should create slash command files.
	cmdDir := filepath.Join(dir, "beads-app", ".claude", "commands")
	if _, err := os.Stat(cmdDir); os.IsNotExist(err) {
		t.Error("beads kit did not create .claude/commands directory")
	}
}

func TestNewCommandStackOptions(t *testing.T) {
	stacks := []string{"go", "rust", "next", "bare"}

	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			resetNewFlags()
			setupConfigOverride(t)

			dir := t.TempDir()
			rootCmd.SetArgs([]string{"new", "stack-" + stack, "--stack", stack, "--path", dir, "--no-git"})
			err := rootCmd.Execute()
			if err != nil {
				t.Fatalf("new --stack %s error = %v", stack, err)
			}

			projectDir := filepath.Join(dir, "stack-"+stack)
			claudeMD := filepath.Join(projectDir, "CLAUDE.md")
			if _, err := os.Stat(claudeMD); os.IsNotExist(err) {
				t.Errorf("CLAUDE.md not created for stack %s", stack)
			}
		})
	}
}

func TestNewCommandNoGitFlag(t *testing.T) {
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	rootCmd.SetArgs([]string{"new", "no-git-project", "--no-git", "--path", dir})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("new --no-git error = %v", err)
	}

	gitDir := filepath.Join(dir, "no-git-project", ".git")
	if _, err := os.Stat(gitDir); !os.IsNotExist(err) {
		t.Error("--no-git should skip git init, but .git directory exists")
	}
}

func TestNewCommandExistingNonEmptyDir(t *testing.T) {
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	projectDir := filepath.Join(dir, "existing-project")
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Create a file to make it non-empty.
	if err := os.WriteFile(filepath.Join(projectDir, "file.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}

	rootCmd.SetArgs([]string{"new", "existing-project", "--path", dir, "--no-git"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for existing non-empty directory, got nil")
	}
}

func TestNewCommandToolsFlag(t *testing.T) {
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	rootCmd.SetArgs([]string{
		"new", "tools-project",
		"--tools", "claude,cursor,copilot",
		"--path", dir,
		"--no-git",
	})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("new --tools error = %v", err)
	}

	projectDir := filepath.Join(dir, "tools-project")
	if _, err := os.Stat(projectDir); os.IsNotExist(err) {
		t.Fatal("project directory not created")
	}
}

func TestNewCommandHereFlag(t *testing.T) {
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()

	// Change to temp dir for --here.
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	rootCmd.SetArgs([]string{"new", "--here", "--no-git"})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("new --here error = %v", err)
	}

	// Should create CLAUDE.md in the current directory.
	claudeMD := filepath.Join(dir, "CLAUDE.md")
	if _, err := os.Stat(claudeMD); os.IsNotExist(err) {
		t.Error("--here did not scaffold in current directory")
	}
}
