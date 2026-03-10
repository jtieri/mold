package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jtieri/mold/internal/config"
	"github.com/jtieri/mold/internal/scaffold"
)

// resetUpgradeFlags restores upgradeFlags to zero values between tests.
func resetUpgradeFlags() {
	upgradeFlags.dryRun = false
	upgradeFlags.force = false
}

// --- upgradeCmd structure tests ---

func TestUpgradeCommandStructure(t *testing.T) {
	if upgradeCmd.Use != "upgrade" {
		t.Errorf("upgradeCmd.Use = %q, want %q", upgradeCmd.Use, "upgrade")
	}
	if upgradeCmd.Short == "" {
		t.Error("upgradeCmd.Short is empty")
	}
	if upgradeCmd.Long == "" {
		t.Error("upgradeCmd.Long is empty")
	}
	if upgradeCmd.RunE == nil {
		t.Error("upgradeCmd.RunE is nil")
	}
}

func TestUpgradeCommandFlags(t *testing.T) {
	flags := upgradeCmd.Flags()

	tests := []struct {
		name string
	}{
		{"dry-run"},
		{"force"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if flags.Lookup(tt.name) == nil {
				t.Errorf("upgradeCmd missing flag %q", tt.name)
			}
		})
	}
}

// --- upgradeCmd execution tests ---

// scaffoldForUpgradeTest creates a project via `mold new` and returns
// the project directory with the working directory changed to it.
func scaffoldForUpgradeTest(t *testing.T) string {
	t.Helper()
	resetNewFlags()
	resetUpgradeFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	rootCmd.SetArgs([]string{"new", "upgrade-test", "--path", dir, "--no-git"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("scaffolding project: %v", err)
	}

	projectDir := filepath.Join(dir, "upgrade-test")

	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(projectDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	return projectDir
}

func TestUpgradeNoChanges(t *testing.T) {
	resetNewFlags()
	resetUpgradeFlags()
	_ = scaffoldForUpgradeTest(t)

	rootCmd.SetArgs([]string{"upgrade"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("upgrade error = %v", err)
	}
}

func TestUpgradeDryRun(t *testing.T) {
	resetNewFlags()
	resetUpgradeFlags()
	projectDir := scaffoldForUpgradeTest(t)

	// Delete a file so upgrade has work to do.
	os.Remove(filepath.Join(projectDir, "docs", "TODO.md"))

	rootCmd.SetArgs([]string{"upgrade", "--dry-run"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("upgrade --dry-run error = %v", err)
	}

	// File should still be deleted (dry run doesn't write).
	if _, err := os.Stat(filepath.Join(projectDir, "docs", "TODO.md")); !os.IsNotExist(err) {
		t.Error("--dry-run should not recreate deleted files")
	}
}

func TestUpgradeRecreatesDeletedFile(t *testing.T) {
	resetNewFlags()
	resetUpgradeFlags()
	projectDir := scaffoldForUpgradeTest(t)

	todoPath := filepath.Join(projectDir, "docs", "TODO.md")
	os.Remove(todoPath)
	if _, err := os.Stat(todoPath); !os.IsNotExist(err) {
		t.Fatal("file should be deleted before upgrade")
	}

	rootCmd.SetArgs([]string{"upgrade"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("upgrade error = %v", err)
	}

	if _, err := os.Stat(todoPath); os.IsNotExist(err) {
		t.Error("upgrade should recreate deleted file")
	}
}

func TestUpgradePreservesModifiedFile(t *testing.T) {
	resetNewFlags()
	resetUpgradeFlags()
	projectDir := scaffoldForUpgradeTest(t)

	claudePath := filepath.Join(projectDir, "CLAUDE.md")
	customContent := "user customized content\n"
	if err := os.WriteFile(claudePath, []byte(customContent), 0o644); err != nil {
		t.Fatal(err)
	}

	rootCmd.SetArgs([]string{"upgrade"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("upgrade error = %v", err)
	}

	got, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != customContent {
		t.Error("upgrade overwrote user-modified file without --force")
	}
}

func TestUpgradeForceOverwritesModified(t *testing.T) {
	resetNewFlags()
	resetUpgradeFlags()
	projectDir := scaffoldForUpgradeTest(t)

	claudePath := filepath.Join(projectDir, "CLAUDE.md")
	if err := os.WriteFile(claudePath, []byte("user content"), 0o644); err != nil {
		t.Fatal(err)
	}

	rootCmd.SetArgs([]string{"upgrade", "--force"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("upgrade --force error = %v", err)
	}

	got, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) == "user content" {
		t.Error("--force should overwrite user-modified file")
	}
}

func TestUpgradeMissingMetadata(t *testing.T) {
	resetNewFlags()
	resetUpgradeFlags()
	setupConfigOverride(t)

	// Create a directory without .mold.toml.
	dir := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(origWd) })

	rootCmd.SetArgs([]string{"upgrade"})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing .mold.toml, got nil")
	}
}

func TestUpgradeRejectsArguments(t *testing.T) {
	resetNewFlags()
	resetUpgradeFlags()
	setupConfigOverride(t)

	rootCmd.SetArgs([]string{"upgrade", "some-arg"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("upgrade should reject positional arguments")
	}
}

func TestUpgradeUpdatesMetadataVersion(t *testing.T) {
	resetNewFlags()
	resetUpgradeFlags()
	projectDir := scaffoldForUpgradeTest(t)

	rootCmd.SetArgs([]string{"upgrade"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("upgrade error = %v", err)
	}

	meta, err := scaffold.ReadMetadata(projectDir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}

	// version is the package-level var in root.go, defaults to "dev".
	if meta.Version != version {
		t.Errorf("metadata version = %q, want %q", meta.Version, version)
	}
}

func TestNewCommandCreatesMetadata(t *testing.T) {
	resetNewFlags()
	setupConfigOverride(t)

	dir := t.TempDir()
	rootCmd.SetArgs([]string{"new", "meta-test", "--path", dir, "--no-git"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("new error = %v", err)
	}

	projectDir := filepath.Join(dir, "meta-test")
	metaPath := filepath.Join(projectDir, scaffold.MetadataFile)
	if _, err := os.Stat(metaPath); os.IsNotExist(err) {
		t.Error(".mold.toml was not created by mold new")
	}

	meta, err := scaffold.ReadMetadata(projectDir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}
	if meta.Kit != "original" {
		t.Errorf("Kit = %q, want %q", meta.Kit, "original")
	}
}

func TestInitCommandCreatesMetadata(t *testing.T) {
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

	rootCmd.SetArgs([]string{"init"})
	err = rootCmd.Execute()
	if err != nil {
		t.Fatalf("init error = %v", err)
	}

	metaPath := filepath.Join(dir, scaffold.MetadataFile)
	if _, err := os.Stat(metaPath); os.IsNotExist(err) {
		t.Error(".mold.toml was not created by mold init")
	}
}
