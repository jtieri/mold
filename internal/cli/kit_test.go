package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jtieri/mold/internal/config"
	"github.com/jtieri/mold/internal/kit"
)

// createTestKit creates a minimal custom kit directory for testing.
func createTestKit(t *testing.T, name, description string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	kitToml := "name = " + `"` + name + `"` + "\n" + "description = " + `"` + description + `"` + "\n"
	os.WriteFile(filepath.Join(dir, "kit.toml"), []byte(kitToml), 0o644)
	os.WriteFile(filepath.Join(dir, "README.md.tmpl"), []byte("# {{.ProjectName}}"), 0o644)
	return dir
}

func TestKitListShowsBothKits(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	defer func() { config.BaseDirOverride = "" }()

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"kit", "list"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "original") {
		t.Errorf("output missing 'original': %s", out)
	}
	if !strings.Contains(out, "beads") {
		t.Errorf("output missing 'beads': %s", out)
	}
	if !strings.Contains(out, "Available kits:") {
		t.Errorf("output missing header: %s", out)
	}
}

func TestKitListMarksDefault(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	defer func() { config.BaseDirOverride = "" }()

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"kit", "list"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "(default)") {
		t.Errorf("output missing '(default)' marker: %s", out)
	}

	// The default kit is "original" — verify its line has the marker.
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "original") {
			if !strings.Contains(line, "(default)") {
				t.Errorf("original line missing (default): %s", line)
			}
		}
		if strings.Contains(line, "beads") && strings.Contains(line, "(default)") {
			t.Errorf("beads should not be default: %s", line)
		}
	}
}

func TestKitListCustomDefault(t *testing.T) {
	tmpDir := t.TempDir()
	config.BaseDirOverride = tmpDir
	defer func() { config.BaseDirOverride = "" }()

	// Set beads as the default kit.
	cfg := config.Default()
	cfg.DefaultKit = "beads"
	if err := config.Save(cfg); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"kit", "list"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	out := buf.String()
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "beads") {
			if !strings.Contains(line, "(default)") {
				t.Errorf("beads line missing (default): %s", line)
			}
		}
		if strings.Contains(line, "original") && strings.Contains(line, "(default)") {
			t.Errorf("original should not be default: %s", line)
		}
	}
}

func TestKitInfoOriginal(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"kit", "info", "original"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "Kit: original") {
		t.Errorf("output missing 'Kit: original': %s", out)
	}
	if !strings.Contains(out, "Description:") {
		t.Errorf("output missing 'Description:': %s", out)
	}
	if !strings.Contains(out, "Files:") {
		t.Errorf("output missing 'Files:': %s", out)
	}
	if !strings.Contains(out, "CLAUDE.md") {
		t.Errorf("output missing 'CLAUDE.md': %s", out)
	}
	if !strings.Contains(out, ".claude/settings.json") {
		t.Errorf("output missing '.claude/settings.json': %s", out)
	}
}

func TestKitInfoBeads(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"kit", "info", "beads"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "Kit: beads") {
		t.Errorf("output missing 'Kit: beads': %s", out)
	}
	if !strings.Contains(out, "Files:") {
		t.Errorf("output missing 'Files:': %s", out)
	}
	if !strings.Contains(out, ".claude/commands/feature.md") {
		t.Errorf("output missing '.claude/commands/feature.md': %s", out)
	}
}

func TestKitInfoUnknown(t *testing.T) {
	rootCmd.SetArgs([]string{"kit", "info", "nonexistent"})

	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for unknown kit, got nil")
	}
	if !strings.Contains(err.Error(), "nonexistent") {
		t.Errorf("error should mention kit name: %v", err)
	}
	if !strings.Contains(err.Error(), "mold kit list") {
		t.Errorf("error should suggest 'mold kit list': %v", err)
	}
}

func TestKitInfoNoArgs(t *testing.T) {
	rootCmd.SetArgs([]string{"kit", "info"})

	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing args, got nil")
	}
}

func TestKitAddAndList(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	defer func() { config.BaseDirOverride = "" }()

	kitDir := createTestKit(t, "company-kit", "Company standard setup")
	defer kit.Unregister("company-kit")

	// Add the custom kit.
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"kit", "add", kitDir})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("kit add error = %v", err)
	}
	if !strings.Contains(buf.String(), "Registered custom kit") {
		t.Errorf("expected registration message, got: %s", buf.String())
	}

	// List should now show the custom kit.
	buf.Reset()
	rootCmd.SetArgs([]string{"kit", "list"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("kit list error = %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "company-kit") {
		t.Errorf("kit list missing 'company-kit': %s", out)
	}
	if !strings.Contains(out, "(custom)") {
		t.Errorf("kit list missing '(custom)' marker: %s", out)
	}
}

func TestKitAddDuplicate(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	defer func() { config.BaseDirOverride = "" }()

	kitDir := createTestKit(t, "dup-kit", "Duplicate test")
	defer kit.Unregister("dup-kit")

	// First add should succeed.
	rootCmd.SetArgs([]string{"kit", "add", kitDir})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("first add error = %v", err)
	}

	// Second add should fail with duplicate error.
	rootCmd.SetArgs([]string{"kit", "add", kitDir})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for duplicate kit, got nil")
	}
	if !strings.Contains(err.Error(), "already") {
		t.Errorf("error should mention 'already': %v", err)
	}
}

func TestKitAddBuiltinNameConflict(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	defer func() { config.BaseDirOverride = "" }()

	// Create a kit with the name "original" which conflicts with built-in.
	kitDir := createTestKit(t, "original", "Conflicting kit")

	rootCmd.SetArgs([]string{"kit", "add", kitDir})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for built-in name conflict, got nil")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Errorf("error should mention 'already exists': %v", err)
	}
}

func TestKitAddInvalidPath(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	defer func() { config.BaseDirOverride = "" }()

	rootCmd.SetArgs([]string{"kit", "add", "/nonexistent/path"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for nonexistent path, got nil")
	}
}

func TestKitAddNoArgs(t *testing.T) {
	rootCmd.SetArgs([]string{"kit", "add"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing args, got nil")
	}
}

func TestKitRemove(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	defer func() { config.BaseDirOverride = "" }()

	kitDir := createTestKit(t, "rm-kit", "Remove test")
	defer kit.Unregister("rm-kit")

	// Add first.
	rootCmd.SetArgs([]string{"kit", "add", kitDir})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("kit add error = %v", err)
	}

	// Remove.
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"kit", "remove", "rm-kit"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("kit remove error = %v", err)
	}
	if !strings.Contains(buf.String(), "Removed custom kit") {
		t.Errorf("expected removal message, got: %s", buf.String())
	}

	// List should no longer show the kit.
	buf.Reset()
	rootCmd.SetArgs([]string{"kit", "list"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("kit list error = %v", err)
	}
	if strings.Contains(buf.String(), "rm-kit") {
		t.Errorf("kit list should not contain 'rm-kit' after removal: %s", buf.String())
	}
}

func TestKitRemoveNonexistent(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	defer func() { config.BaseDirOverride = "" }()

	rootCmd.SetArgs([]string{"kit", "remove", "nonexistent-kit"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for nonexistent kit, got nil")
	}
	if !strings.Contains(err.Error(), "no custom kit") {
		t.Errorf("error should mention 'no custom kit': %v", err)
	}
}

func TestKitRemoveNoArgs(t *testing.T) {
	rootCmd.SetArgs([]string{"kit", "remove"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing args, got nil")
	}
}

func TestNewCommandKitFlag(t *testing.T) {
	resetNewFlags()
	config.BaseDirOverride = t.TempDir()
	defer func() { config.BaseDirOverride = "" }()

	kitDir := createTestKit(t, "flag-kit", "Kit flag test")
	defer kit.Unregister("flag-kit")

	// Register the custom kit in config.
	cfg := config.Default()
	cfg.CustomKits["flag-kit"] = config.CustomKitEntry{Path: kitDir}
	if err := config.Save(cfg); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	dir := t.TempDir()
	rootCmd.SetArgs([]string{"new", "kit-test", "--kit", "flag-kit", "--path", dir, "--no-git"})
	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("new --kit error = %v", err)
	}

	// Verify the project was created with the custom kit's files.
	projectDir := filepath.Join(dir, "kit-test")
	readme := filepath.Join(projectDir, "README.md")
	if _, err := os.Stat(readme); os.IsNotExist(err) {
		t.Error("README.md was not created by custom kit")
	}
}

func TestNewCommandKitFlagUnknown(t *testing.T) {
	resetNewFlags()
	config.BaseDirOverride = t.TempDir()
	defer func() { config.BaseDirOverride = "" }()

	dir := t.TempDir()
	rootCmd.SetArgs([]string{"new", "bad-kit-test", "--kit", "nonexistent-kit", "--path", dir, "--no-git"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for unknown kit, got nil")
	}
	if !strings.Contains(err.Error(), "nonexistent-kit") {
		t.Errorf("error should mention kit name: %v", err)
	}
}

func TestNewCommandKitFlagHasFlag(t *testing.T) {
	flags := newCmd.Flags()
	if flags.Lookup("kit") == nil {
		t.Error("newCmd missing flag 'kit'")
	}
}

func TestKitInfoCustomKit(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	defer func() { config.BaseDirOverride = "" }()

	kitDir := createTestKit(t, "info-custom-kit", "Info test custom kit")
	defer kit.Unregister("info-custom-kit")

	// Register the custom kit.
	cfg := config.Default()
	cfg.CustomKits["info-custom-kit"] = config.CustomKitEntry{Path: kitDir}
	if err := config.Save(cfg); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"kit", "info", "info-custom-kit"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("kit info error = %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "Kit: info-custom-kit") {
		t.Errorf("output missing 'Kit: info-custom-kit': %s", out)
	}
	if !strings.Contains(out, "README.md") {
		t.Errorf("output missing 'README.md': %s", out)
	}
}
