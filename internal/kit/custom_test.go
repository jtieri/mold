package kit

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// setupTestKit creates a temporary kit directory with kit.toml and a template file.
func setupTestKit(t *testing.T, name, description string) string {
	t.Helper()
	dir := t.TempDir()

	kitToml := "name = " + `"` + name + `"` + "\n" + "description = " + `"` + description + `"` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "kit.toml"), []byte(kitToml), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md.tmpl"), []byte("# {{.ProjectName}}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"key":"value"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoadCustomKit(t *testing.T) {
	dir := setupTestKit(t, "test-kit", "A test kit")

	ck, err := LoadCustomKit(dir)
	if err != nil {
		t.Fatalf("LoadCustomKit() error = %v", err)
	}
	if ck.Name() != "test-kit" {
		t.Errorf("Name() = %q, want %q", ck.Name(), "test-kit")
	}
	if ck.Description() != "A test kit" {
		t.Errorf("Description() = %q, want %q", ck.Description(), "A test kit")
	}
	if ck.Dir() != dir {
		t.Errorf("Dir() = %q, want %q", ck.Dir(), dir)
	}
}

func TestCustomKitFiles(t *testing.T) {
	dir := setupTestKit(t, "file-kit", "File test")

	ck, err := LoadCustomKit(dir)
	if err != nil {
		t.Fatalf("LoadCustomKit() error = %v", err)
	}

	files := ck.Files()
	if len(files) != 2 {
		t.Fatalf("Files() returned %d files, want 2", len(files))
	}

	found := map[string]bool{}
	for _, f := range files {
		found[f.DstPath] = true
		if f.DstPath == "README.md" {
			if !f.IsTemplate {
				t.Error("README.md.tmpl should be marked as template")
			}
			if f.SrcPath != "README.md.tmpl" {
				t.Errorf("SrcPath = %q, want %q", f.SrcPath, "README.md.tmpl")
			}
		}
		if f.DstPath == "config.json" {
			if f.IsTemplate {
				t.Error("config.json should not be marked as template")
			}
		}
	}
	if !found["README.md"] {
		t.Error("missing README.md in Files()")
	}
	if !found["config.json"] {
		t.Error("missing config.json in Files()")
	}
}

func TestCustomKitFS(t *testing.T) {
	dir := setupTestKit(t, "fs-kit", "FS test")

	ck, err := LoadCustomKit(dir)
	if err != nil {
		t.Fatalf("LoadCustomKit() error = %v", err)
	}

	fsys := ck.FS()
	if fsys == nil {
		t.Fatal("FS() returned nil")
	}

	// Verify we can read template files from the FS.
	for _, f := range ck.Files() {
		file, err := fsys.Open(f.SrcPath)
		if err != nil {
			t.Errorf("cannot open %s in FS: %v", f.SrcPath, err)
		} else {
			file.Close()
		}
	}
}

func TestCustomKitPostInstall(t *testing.T) {
	dir := setupTestKit(t, "post-kit", "PostInstall test")

	ck, err := LoadCustomKit(dir)
	if err != nil {
		t.Fatalf("LoadCustomKit() error = %v", err)
	}

	if err := ck.PostInstall(context.Background(), t.TempDir()); err != nil {
		t.Errorf("PostInstall() error = %v", err)
	}
}

func TestLoadCustomKitMissingKitToml(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("content"), 0o644)

	_, err := LoadCustomKit(dir)
	if err == nil {
		t.Fatal("expected error for missing kit.toml, got nil")
	}
}

func TestLoadCustomKitEmptyName(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "kit.toml"), []byte(`description = "no name"`), 0o644)
	os.WriteFile(filepath.Join(dir, "file.txt"), []byte("content"), 0o644)

	_, err := LoadCustomKit(dir)
	if err == nil {
		t.Fatal("expected error for empty name, got nil")
	}
}

func TestLoadCustomKitNoTemplateFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "kit.toml"), []byte(`name = "empty-kit"`+"\n"), 0o644)

	_, err := LoadCustomKit(dir)
	if err == nil {
		t.Fatal("expected error for kit with no files, got nil")
	}
}

func TestLoadCustomKitNonExistentDir(t *testing.T) {
	_, err := LoadCustomKit("/nonexistent/path/to/kit")
	if err == nil {
		t.Fatal("expected error for nonexistent directory, got nil")
	}
}

func TestLoadCustomKitNotADirectory(t *testing.T) {
	f := filepath.Join(t.TempDir(), "file.txt")
	os.WriteFile(f, []byte("not a dir"), 0o644)

	_, err := LoadCustomKit(f)
	if err == nil {
		t.Fatal("expected error for file path, got nil")
	}
}

func TestCustomKitSkipsVCSDirs(t *testing.T) {
	dir := setupTestKit(t, "vcs-kit", "VCS test")

	// Create VCS directories with files — these should be skipped.
	for _, vcs := range []string{".git", ".hg", ".svn"} {
		vcsDir := filepath.Join(dir, vcs)
		os.MkdirAll(vcsDir, 0o755)
		os.WriteFile(filepath.Join(vcsDir, "data.txt"), []byte("vcs"), 0o644)
	}

	ck, err := LoadCustomKit(dir)
	if err != nil {
		t.Fatalf("LoadCustomKit() error = %v", err)
	}

	for _, f := range ck.Files() {
		for _, vcs := range []string{".git", ".hg", ".svn"} {
			if filepath.Dir(f.DstPath) == vcs {
				t.Errorf("VCS file should be skipped: %s", f.DstPath)
			}
		}
	}
}

func TestCustomKitIncludesDotClaudeDir(t *testing.T) {
	dir := setupTestKit(t, "claude-kit", "Claude dir test")

	// Create .claude/commands/ directory with a command file.
	cmdDir := filepath.Join(dir, ".claude", "commands")
	os.MkdirAll(cmdDir, 0o755)
	os.WriteFile(filepath.Join(cmdDir, "review.md"), []byte("review command"), 0o644)

	ck, err := LoadCustomKit(dir)
	if err != nil {
		t.Fatalf("LoadCustomKit() error = %v", err)
	}

	found := false
	for _, f := range ck.Files() {
		if f.DstPath == filepath.Join(".claude", "commands", "review.md") {
			found = true
		}
	}
	if !found {
		t.Error("missing .claude/commands/review.md — hidden directories like .claude/ should be included")
	}
}

func TestCustomKitIncludesDotGithubDir(t *testing.T) {
	dir := setupTestKit(t, "github-kit", "GitHub dir test")

	// Create .github/workflows/ directory with a workflow file.
	wfDir := filepath.Join(dir, ".github", "workflows")
	os.MkdirAll(wfDir, 0o755)
	os.WriteFile(filepath.Join(wfDir, "ci.yml"), []byte("ci workflow"), 0o644)

	ck, err := LoadCustomKit(dir)
	if err != nil {
		t.Fatalf("LoadCustomKit() error = %v", err)
	}

	found := false
	for _, f := range ck.Files() {
		if f.DstPath == filepath.Join(".github", "workflows", "ci.yml") {
			found = true
		}
	}
	if !found {
		t.Error("missing .github/workflows/ci.yml — hidden directories like .github/ should be included")
	}
}

func TestCustomKitSubdirectories(t *testing.T) {
	dir := setupTestKit(t, "sub-kit", "Subdir test")

	// Create a subdirectory with a file.
	subDir := filepath.Join(dir, "commands")
	os.MkdirAll(subDir, 0o755)
	os.WriteFile(filepath.Join(subDir, "review.md.tmpl"), []byte("review"), 0o644)

	ck, err := LoadCustomKit(dir)
	if err != nil {
		t.Fatalf("LoadCustomKit() error = %v", err)
	}

	found := false
	for _, f := range ck.Files() {
		if f.DstPath == filepath.Join("commands", "review.md") {
			found = true
			if !f.IsTemplate {
				t.Error("commands/review.md.tmpl should be marked as template")
			}
		}
	}
	if !found {
		t.Error("missing commands/review.md in Files()")
	}
}

func TestRegisterAndGetCustomKit(t *testing.T) {
	dir := setupTestKit(t, "reg-kit", "Register test")

	ck, err := LoadCustomKit(dir)
	if err != nil {
		t.Fatalf("LoadCustomKit() error = %v", err)
	}

	Register(ck)
	defer Unregister("reg-kit")

	k, err := Get("reg-kit")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if k.Name() != "reg-kit" {
		t.Errorf("Name() = %q, want %q", k.Name(), "reg-kit")
	}
}

func TestUnregister(t *testing.T) {
	dir := setupTestKit(t, "unreg-kit", "Unregister test")

	ck, err := LoadCustomKit(dir)
	if err != nil {
		t.Fatalf("LoadCustomKit() error = %v", err)
	}

	Register(ck)
	Unregister("unreg-kit")

	if _, err := Get("unreg-kit"); err == nil {
		t.Error("Get() should error after Unregister()")
	}
}
