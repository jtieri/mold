package kit

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestForgeKitInterface(t *testing.T) {
	var _ Kit = (*ForgeKit)(nil)
}

func TestForgeKitName(t *testing.T) {
	k := &ForgeKit{}
	if got := k.Name(); got != "forge" {
		t.Errorf("Name() = %q, want %q", got, "forge")
	}
}

func TestForgeKitDescription(t *testing.T) {
	k := &ForgeKit{}
	desc := k.Description()
	if desc == "" {
		t.Fatal("Description() is empty")
	}
	if !strings.Contains(strings.ToLower(desc), "lifecycle") {
		t.Errorf("Description() = %q, want it to contain 'lifecycle'", desc)
	}
}

func TestForgeKitFiles(t *testing.T) {
	k := &ForgeKit{}
	files := k.Files()
	if got := len(files); got != 48 {
		t.Errorf("Files() returned %d files, want 48", got)
	}
}

func TestForgeKitFilesTemplateFlag(t *testing.T) {
	k := &ForgeKit{}
	for _, f := range k.Files() {
		isTmpl := strings.HasSuffix(f.SrcPath, ".tmpl")
		if f.IsTemplate != isTmpl {
			t.Errorf("file %s: IsTemplate=%v, but SrcPath ends with .tmpl=%v",
				f.SrcPath, f.IsTemplate, isTmpl)
		}
	}
}

func TestForgeKitFS(t *testing.T) {
	k := &ForgeKit{}
	fsys := k.FS()
	if fsys == nil {
		t.Fatal("FS() returned nil")
	}
	f, err := fsys.Open("forge/CLAUDE.md.tmpl")
	if err != nil {
		t.Fatalf("cannot open forge/CLAUDE.md.tmpl in embedded FS: %v", err)
	}
	f.Close()
}

func TestForgeKitRegistered(t *testing.T) {
	k, err := Get("forge")
	if err != nil {
		t.Fatalf("Get(forge) error = %v", err)
	}
	if k == nil {
		t.Fatal("Get(forge) returned nil")
	}
	if k.Name() != "forge" {
		t.Errorf("Name() = %q, want %q", k.Name(), "forge")
	}
}

func TestForgeKitInList(t *testing.T) {
	names := List()
	found := false
	for _, name := range names {
		if name == "forge" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("List() = %v, missing 'forge'", names)
	}
}

func TestForgeKitPostInstallNoBeads(t *testing.T) {
	called := false
	k := &ForgeKit{
		BdInstaller: InstallerFunc(func(_ context.Context, _ string) error {
			called = true
			return nil
		}),
		useBeads: false,
	}
	if err := k.PostInstall(context.Background(), t.TempDir()); err != nil {
		t.Errorf("PostInstall() error = %v", err)
	}
	if called {
		t.Error("installer should not be called when useBeads=false")
	}
}

func TestForgeKitPostInstallWithBeads(t *testing.T) {
	called := false
	var gotDir string
	k := &ForgeKit{
		BdInstaller: InstallerFunc(func(_ context.Context, dir string) error {
			called = true
			gotDir = dir
			return nil
		}),
		useBeads: true,
	}
	dir := t.TempDir()
	if err := k.PostInstall(context.Background(), dir); err != nil {
		t.Errorf("PostInstall() error = %v", err)
	}
	if !called {
		t.Error("installer was not called when useBeads=true")
	}
	if gotDir != dir {
		t.Errorf("installer called with dir=%q, want %q", gotDir, dir)
	}
}

func TestForgeKitPostInstallWithNoopInstaller(t *testing.T) {
	k := &ForgeKit{
		BdInstaller: NoopInstaller,
		useBeads:    true,
	}
	if err := k.PostInstall(context.Background(), t.TempDir()); err != nil {
		t.Errorf("PostInstall() with NoopInstaller error = %v", err)
	}
}

func TestForgeKitPostInstallError(t *testing.T) {
	wantErr := fmt.Errorf("install failed")
	k := &ForgeKit{
		BdInstaller: InstallerFunc(func(_ context.Context, _ string) error {
			return wantErr
		}),
		useBeads: true,
	}
	if err := k.PostInstall(context.Background(), t.TempDir()); err != wantErr {
		t.Errorf("PostInstall() error = %v, want %v", err, wantErr)
	}
}

func TestForgeKitSlashCommands(t *testing.T) {
	k := &ForgeKit{}
	files := k.Files()

	commandFiles := make(map[string]bool)
	for _, f := range files {
		if strings.HasPrefix(f.DstPath, ".claude/commands/") {
			commandFiles[f.DstPath] = true
		}
	}

	if got := len(commandFiles); got != 12 {
		t.Errorf("found %d command files, want 12", got)
	}

	wantCommands := []string{
		".claude/commands/define.md",
		".claude/commands/delegate.md",
		".claude/commands/design.md",
		".claude/commands/develop.md",
		".claude/commands/ideate.md",
		".claude/commands/iterate.md",
		".claude/commands/launch.md",
		".claude/commands/research.md",
		".claude/commands/session-end.md",
		".claude/commands/session-start.md",
		".claude/commands/status.md",
		".claude/commands/test.md",
	}
	for _, cmd := range wantCommands {
		if !commandFiles[cmd] {
			t.Errorf("missing command file %s", cmd)
		}
	}
}

func TestForgeKitStageDirectories(t *testing.T) {
	k := &ForgeKit{}
	files := k.Files()

	stages := map[string][]string{
		"forge/01-ideation/":           nil,
		"forge/02-research/":           nil,
		"forge/03-product-definition/": nil,
		"forge/04-design/":             nil,
		"forge/05-development/":        nil,
		"forge/06-testing/":            nil,
		"forge/07-launch/":             nil,
		"forge/08-post-launch/":        nil,
	}

	for _, f := range files {
		for stage := range stages {
			if strings.HasPrefix(f.DstPath, stage) {
				stages[stage] = append(stages[stage], f.DstPath)
			}
		}
	}

	for stage, stageFiles := range stages {
		if len(stageFiles) == 0 {
			t.Errorf("stage %s has no files", stage)
		}
		hasReadme := false
		for _, f := range stageFiles {
			if strings.HasSuffix(f, "README.md") {
				hasReadme = true
				break
			}
		}
		if !hasReadme {
			t.Errorf("stage %s missing README.md", stage)
		}
	}
}

func TestForgeKitSetUseBeads(t *testing.T) {
	k := &ForgeKit{}
	if k.useBeads {
		t.Error("useBeads should default to false")
	}
	k.SetUseBeads(true)
	if !k.useBeads {
		t.Error("SetUseBeads(true) did not set useBeads")
	}
	k.SetUseBeads(false)
	if k.useBeads {
		t.Error("SetUseBeads(false) did not unset useBeads")
	}
}

func TestForgeKitFSCanOpenAllFiles(t *testing.T) {
	k := &ForgeKit{}
	fsys := k.FS()
	for _, f := range k.Files() {
		file, err := fsys.Open(f.SrcPath)
		if err != nil {
			t.Errorf("cannot open %s in embedded FS: %v", f.SrcPath, err)
			continue
		}
		file.Close()
	}
}
