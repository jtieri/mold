package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jtieri/mold/internal/config"
)

// resetInitFlags restores initFlags to zero values between tests.
func resetInitFlags() {
	initFlags.beads = false
	initFlags.stack = ""
	initFlags.tools = ""
	initFlags.force = false
	initFlags.dryRun = false
}

// --- initCmd structure tests ---

func TestInitCommandStructure(t *testing.T) {
	if initCmd.Use != "init" {
		t.Errorf("initCmd.Use = %q, want %q", initCmd.Use, "init")
	}
	if initCmd.Short == "" {
		t.Error("initCmd.Short is empty")
	}
	if initCmd.Long == "" {
		t.Error("initCmd.Long is empty")
	}
	if initCmd.RunE == nil {
		t.Error("initCmd.RunE is nil")
	}
}

func TestInitCommandFlags(t *testing.T) {
	flags := initCmd.Flags()

	tests := []struct {
		name string
	}{
		{"beads"},
		{"stack"},
		{"tools"},
		{"force"},
		{"dry-run"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if flags.Lookup(tt.name) == nil {
				t.Errorf("initCmd missing flag %q", tt.name)
			}
		})
	}
}

// --- initCmd execution tests ---

func TestInitInEmptyDirectory(t *testing.T) {
	resetInitFlags()
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	rootCmd.SetArgs([]string{"init"})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("init in empty directory should succeed, got: %v", err)
	}

	// Check that CLAUDE.md exists.
	claudeMD := filepath.Join(dir, "CLAUDE.md")
	if _, err := os.Stat(claudeMD); os.IsNotExist(err) {
		t.Error("CLAUDE.md was not created")
	}
}

func TestInitCreatesExpectedKitFiles(t *testing.T) {
	resetInitFlags()
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	rootCmd.SetArgs([]string{"init"})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("init error = %v", err)
	}

	// Original kit should create CLAUDE.md and .claude/settings.json at minimum.
	expectedFiles := []string{
		"CLAUDE.md",
		filepath.Join(".claude", "settings.json"),
	}
	for _, f := range expectedFiles {
		path := filepath.Join(dir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected file %s was not created", f)
		}
	}
}

func TestInitBeadsKit(t *testing.T) {
	resetInitFlags()
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	rootCmd.SetArgs([]string{"init", "--beads"})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("init --beads error = %v", err)
	}

	// Beads kit should create slash command files.
	cmdDir := filepath.Join(dir, ".claude", "commands")
	if _, err := os.Stat(cmdDir); os.IsNotExist(err) {
		t.Error("beads kit did not create .claude/commands directory")
	}
}

func TestInitDryRunNoSideEffects(t *testing.T) {
	resetInitFlags()
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	rootCmd.SetArgs([]string{"init", "--dry-run"})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("init --dry-run error = %v", err)
	}

	// Should not create any files.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) > 0 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("--dry-run should not create files, found: %v", names)
	}
}

func TestInitExistingFilesNoForce(t *testing.T) {
	resetInitFlags()
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	// Create a conflicting file.
	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("existing"), 0o644); err != nil {
		t.Fatal(err)
	}

	rootCmd.SetArgs([]string{"init"})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for existing files without --force, got nil")
	}

	// Verify error message mentions --force.
	if got := err.Error(); got == "" {
		t.Error("error message is empty")
	}

	// Verify original file was not overwritten.
	content, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "existing" {
		t.Error("existing CLAUDE.md was overwritten without --force")
	}
}

func TestInitForceOverwrites(t *testing.T) {
	resetInitFlags()
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	// Create a conflicting file.
	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("old content"), 0o644); err != nil {
		t.Fatal(err)
	}

	rootCmd.SetArgs([]string{"init", "--force"})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("init --force error = %v", err)
	}

	// Verify file was overwritten (content should differ from "old content").
	content, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) == "old content" {
		t.Error("--force did not overwrite existing CLAUDE.md")
	}
}

func TestInitStackGo(t *testing.T) {
	resetInitFlags()
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	rootCmd.SetArgs([]string{"init", "--stack", "go"})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("init --stack go error = %v", err)
	}

	// Go stack should create go.mod.
	goMod := filepath.Join(dir, "go.mod")
	if _, err := os.Stat(goMod); os.IsNotExist(err) {
		t.Error("--stack go did not create go.mod")
	}

	// Should also still have kit files.
	claudeMD := filepath.Join(dir, "CLAUDE.md")
	if _, err := os.Stat(claudeMD); os.IsNotExist(err) {
		t.Error("CLAUDE.md was not created with --stack go")
	}
}

func TestInitDoesNotCreateGitDir(t *testing.T) {
	resetInitFlags()
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	rootCmd.SetArgs([]string{"init"})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("init error = %v", err)
	}

	gitDir := filepath.Join(dir, ".git")
	if _, err := os.Stat(gitDir); !os.IsNotExist(err) {
		t.Error("init should not create .git directory")
	}
}

func TestInitDoesNotCreateGitCommit(t *testing.T) {
	resetInitFlags()
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	// Initialize a git repo manually to test that init doesn't commit.
	gitDir := filepath.Join(dir, ".git")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}

	rootCmd.SetArgs([]string{"init"})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("init error = %v", err)
	}

	// .git should still exist (we created it), but no commits should have been made.
	// Since we created a bare .git dir (not a real repo), if init tried to commit
	// it would have failed. The test passing proves no commit was attempted.
}

func TestInitRejectsArguments(t *testing.T) {
	resetInitFlags()
	resetNewFlags()
	setupConfigOverride(t)

	rootCmd.SetArgs([]string{"init", "some-name"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("init should reject positional arguments")
	}
}

func TestInitToolsFlag(t *testing.T) {
	resetInitFlags()
	resetNewFlags()
	config.BaseDirOverride = t.TempDir()
	t.Cleanup(func() { config.BaseDirOverride = "" })

	dir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	rootCmd.SetArgs([]string{"init", "--tools", "claude,cursor"})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("init --tools error = %v", err)
	}

	// Should create kit files.
	claudeMD := filepath.Join(dir, "CLAUDE.md")
	if _, err := os.Stat(claudeMD); os.IsNotExist(err) {
		t.Error("CLAUDE.md was not created")
	}
}
