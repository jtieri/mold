package kit

import (
	"context"
	"testing"
)

func TestOriginalKitRegistered(t *testing.T) {
	k, err := Get("original")
	if err != nil {
		t.Fatalf("Get(original) error = %v", err)
	}
	if k.Name() != "original" {
		t.Errorf("Name() = %q, want %q", k.Name(), "original")
	}
	if k.Description() == "" {
		t.Error("Description() is empty")
	}
}

func TestBeadsKitRegistered(t *testing.T) {
	k, err := Get("beads")
	if err != nil {
		t.Fatalf("Get(beads) error = %v", err)
	}
	if k.Name() != "beads" {
		t.Errorf("Name() = %q, want %q", k.Name(), "beads")
	}
}

func TestGetUnknownKit(t *testing.T) {
	_, err := Get("nonexistent")
	if err == nil {
		t.Error("Get(nonexistent) should return error")
	}
}

func TestListKits(t *testing.T) {
	names := List()
	if len(names) < 2 {
		t.Errorf("List() returned %d kits, want at least 2", len(names))
	}

	found := map[string]bool{}
	for _, name := range names {
		found[name] = true
	}
	if !found["original"] {
		t.Error("List() missing 'original'")
	}
	if !found["beads"] {
		t.Error("List() missing 'beads'")
	}
}

func TestOriginalKitFiles(t *testing.T) {
	k, _ := Get("original")
	files := k.Files()
	if len(files) == 0 {
		t.Fatal("original kit has no files")
	}

	hasClaude := false
	hasSettings := false
	for _, f := range files {
		if f.DstPath == "CLAUDE.md" {
			hasClaude = true
		}
		if f.DstPath == ".claude/settings.json" {
			hasSettings = true
		}
	}
	if !hasClaude {
		t.Error("original kit missing CLAUDE.md")
	}
	if !hasSettings {
		t.Error("original kit missing settings.json")
	}
}

func TestOriginalKitHasCommands(t *testing.T) {
	k, _ := Get("original")
	files := k.Files()

	wantCommands := map[string]bool{
		".claude/commands/review.md":   false,
		".claude/commands/test.md":     false,
		".claude/commands/doc.md":      false,
		".claude/commands/refactor.md": false,
	}

	for _, f := range files {
		if _, ok := wantCommands[f.DstPath]; ok {
			wantCommands[f.DstPath] = true
		}
	}

	for cmd, found := range wantCommands {
		if !found {
			t.Errorf("original kit missing command %s", cmd)
		}
	}
}

func TestBeadsKitUnaffectedByOriginalCommands(t *testing.T) {
	k, _ := Get("beads")
	files := k.Files()

	// Beads should still have its own commands, not the original ones
	hasFeature := false
	hasOriginalDoc := false
	for _, f := range files {
		if f.DstPath == ".claude/commands/feature.md" {
			hasFeature = true
		}
		if f.DstPath == ".claude/commands/doc.md" {
			hasOriginalDoc = true
		}
	}
	if !hasFeature {
		t.Error("beads kit missing its own feature command")
	}
	if hasOriginalDoc {
		t.Error("beads kit should not have original kit's doc command")
	}
}

func TestBeadsKitFiles(t *testing.T) {
	k, _ := Get("beads")
	files := k.Files()

	hasCommands := false
	for _, f := range files {
		if f.DstPath == ".claude/commands/feature.md" {
			hasCommands = true
		}
	}
	if !hasCommands {
		t.Error("beads kit missing slash commands")
	}
}

func TestOriginalKitPostInstall(t *testing.T) {
	k, _ := Get("original")
	// PostInstall should be a no-op
	if err := k.PostInstall(context.Background(), t.TempDir()); err != nil {
		t.Errorf("PostInstall() error = %v", err)
	}
}

func TestOriginalKitHasWorkflow(t *testing.T) {
	k, _ := Get("original")
	files := k.Files()

	found := false
	for _, f := range files {
		if f.DstPath == ".github/workflows/ai-review.yml" {
			found = true
			if !f.IsTemplate {
				t.Error("ai-review.yml should be marked as a template")
			}
		}
	}
	if !found {
		t.Error("original kit missing .github/workflows/ai-review.yml")
	}
}

func TestBeadsKitHasWorkflow(t *testing.T) {
	k, _ := Get("beads")
	files := k.Files()

	found := false
	for _, f := range files {
		if f.DstPath == ".github/workflows/ai-review.yml" {
			found = true
			if !f.IsTemplate {
				t.Error("ai-review.yml should be marked as a template")
			}
		}
	}
	if !found {
		t.Error("beads kit missing .github/workflows/ai-review.yml")
	}
}

func TestBeadsKitPostInstallWithNoopInstaller(t *testing.T) {
	bk := &BeadsKit{BdInstaller: NoopInstaller}
	if err := bk.PostInstall(context.Background(), t.TempDir()); err != nil {
		t.Errorf("PostInstall() with NoopInstaller error = %v", err)
	}
}

func TestBeadsKitPostInstallWithCustomInstaller(t *testing.T) {
	called := false
	bk := &BeadsKit{
		BdInstaller: InstallerFunc(func(_ context.Context, _ string) error {
			called = true
			return nil
		}),
	}
	if err := bk.PostInstall(context.Background(), t.TempDir()); err != nil {
		t.Errorf("PostInstall() error = %v", err)
	}
	if !called {
		t.Error("custom installer was not called")
	}
}

func TestOriginalKitFS(t *testing.T) {
	k, _ := Get("original")
	fsys := k.FS()
	if fsys == nil {
		t.Fatal("FS() returned nil")
	}
	// Verify we can read from it
	files := k.Files()
	for _, f := range files {
		if _, err := fsys.Open(f.SrcPath); err != nil {
			t.Errorf("cannot open %s in embedded FS: %v", f.SrcPath, err)
		}
	}
}
