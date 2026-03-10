package scaffold

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jtieri/mold/internal/kit"
	_ "github.com/jtieri/mold/internal/kit" // register kits via init()
)

// scaffoldProject creates a fresh project and returns its directory.
func scaffoldProject(t *testing.T, kitName, stack string, tools []string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "testproject")
	k := mustGetKit(t, kitName)

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("testproject"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack(stack),
		WithGitInit(false),
		WithTools(tools),
		WithVersion("0.1.0"),
	)
	if err != nil {
		t.Fatalf("scaffoldProject: %v", err)
	}
	return dir
}

// --- Metadata tests ---

func TestWriteAndReadMetadata(t *testing.T) {
	dir := t.TempDir()
	meta := &Metadata{
		Kit:       "original",
		Stack:     "go",
		Tools:     []string{"claude", "cursor"},
		Version:   "0.1.0",
		CreatedAt: "2025-01-01T00:00:00Z",
	}

	if err := WriteMetadata(dir, meta); err != nil {
		t.Fatalf("WriteMetadata: %v", err)
	}

	got, err := ReadMetadata(dir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}

	if got.Kit != meta.Kit {
		t.Errorf("Kit = %q, want %q", got.Kit, meta.Kit)
	}
	if got.Stack != meta.Stack {
		t.Errorf("Stack = %q, want %q", got.Stack, meta.Stack)
	}
	if got.Version != meta.Version {
		t.Errorf("Version = %q, want %q", got.Version, meta.Version)
	}
	if len(got.Tools) != len(meta.Tools) {
		t.Errorf("Tools len = %d, want %d", len(got.Tools), len(meta.Tools))
	}
}

func TestReadMetadataMissing(t *testing.T) {
	dir := t.TempDir()
	_, err := ReadMetadata(dir)
	if err == nil {
		t.Fatal("expected error reading missing .mold.toml")
	}
}

func TestNewMetadata(t *testing.T) {
	m := NewMetadata("original", "go", "0.2.0", []string{"claude"})
	if m.Kit != "original" {
		t.Errorf("Kit = %q, want %q", m.Kit, "original")
	}
	if m.Stack != "go" {
		t.Errorf("Stack = %q, want %q", m.Stack, "go")
	}
	if m.Version != "0.2.0" {
		t.Errorf("Version = %q, want %q", m.Version, "0.2.0")
	}
	if m.CreatedAt == "" {
		t.Error("CreatedAt is empty")
	}
}

// --- Scaffold writes .mold.toml ---

func TestRunWritesMetadata(t *testing.T) {
	dir := scaffoldProject(t, "original", "go", []string{"claude"})

	fileExists(t, filepath.Join(dir, MetadataFile))

	meta, err := ReadMetadata(dir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}
	if meta.Kit != "original" {
		t.Errorf("Kit = %q, want %q", meta.Kit, "original")
	}
	if meta.Stack != "go" {
		t.Errorf("Stack = %q, want %q", meta.Stack, "go")
	}
	if meta.Version != "0.1.0" {
		t.Errorf("Version = %q, want %q", meta.Version, "0.1.0")
	}
}

func TestRunWritesMetadataBeads(t *testing.T) {
	dir := scaffoldProject(t, "beads", "rust", []string{"claude", "cursor"})

	meta, err := ReadMetadata(dir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}
	if meta.Kit != "beads" {
		t.Errorf("Kit = %q, want %q", meta.Kit, "beads")
	}
	if meta.Stack != "rust" {
		t.Errorf("Stack = %q, want %q", meta.Stack, "rust")
	}
}

// --- PlanUpgrade tests ---

func TestPlanUpgradeAllUnchanged(t *testing.T) {
	dir := scaffoldProject(t, "original", "bare", []string{"claude"})

	k := mustGetKit(t, "original")
	meta, err := ReadMetadata(dir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}

	data := buildTemplateData("testproject", "testauthor", meta, k)

	opts := &UpgradeOptions{
		ProjectDir: dir,
		Kit:        k,
		Meta:       meta,
		Data:       data,
		Version:    "0.2.0",
	}

	plans, err := PlanUpgrade(opts)
	if err != nil {
		t.Fatalf("PlanUpgrade: %v", err)
	}

	for _, p := range plans {
		if p.Action != ActionUnchanged {
			t.Errorf("file %s action = %s, want unchanged", p.DstPath, p.Action)
		}
	}
}

func TestPlanUpgradeDetectsModifiedFiles(t *testing.T) {
	dir := scaffoldProject(t, "original", "bare", []string{"claude"})

	// Modify a file.
	claudePath := filepath.Join(dir, "CLAUDE.md")
	if err := os.WriteFile(claudePath, []byte("user customized content"), 0o644); err != nil {
		t.Fatal(err)
	}

	k := mustGetKit(t, "original")
	meta, err := ReadMetadata(dir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}

	data := buildTemplateData("testproject", "testauthor", meta, k)

	opts := &UpgradeOptions{
		ProjectDir: dir,
		Kit:        k,
		Meta:       meta,
		Data:       data,
		Version:    "0.2.0",
	}

	plans, err := PlanUpgrade(opts)
	if err != nil {
		t.Fatalf("PlanUpgrade: %v", err)
	}

	// CLAUDE.md should be skipped (user-modified).
	found := false
	for _, p := range plans {
		if p.DstPath == "CLAUDE.md" {
			found = true
			if p.Action != ActionSkip {
				t.Errorf("CLAUDE.md action = %s, want skip", p.Action)
			}
		}
	}
	if !found {
		t.Error("CLAUDE.md not in plan")
	}
}

func TestPlanUpgradeForceOverwritesModified(t *testing.T) {
	dir := scaffoldProject(t, "original", "bare", []string{"claude"})

	// Modify a file.
	claudePath := filepath.Join(dir, "CLAUDE.md")
	if err := os.WriteFile(claudePath, []byte("user customized content"), 0o644); err != nil {
		t.Fatal(err)
	}

	k := mustGetKit(t, "original")
	meta, err := ReadMetadata(dir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}

	data := buildTemplateData("testproject", "testauthor", meta, k)

	opts := &UpgradeOptions{
		ProjectDir: dir,
		Kit:        k,
		Meta:       meta,
		Data:       data,
		Force:      true,
		Version:    "0.2.0",
	}

	plans, err := PlanUpgrade(opts)
	if err != nil {
		t.Fatalf("PlanUpgrade: %v", err)
	}

	for _, p := range plans {
		if p.DstPath == "CLAUDE.md" {
			if p.Action != ActionUpdate {
				t.Errorf("CLAUDE.md action = %s, want update (--force)", p.Action)
			}
		}
	}
}

func TestPlanUpgradeDetectsNewFiles(t *testing.T) {
	dir := scaffoldProject(t, "original", "bare", []string{"claude"})

	// Delete a file that the kit would generate.
	os.Remove(filepath.Join(dir, "docs", "TODO.md"))

	k := mustGetKit(t, "original")
	meta, err := ReadMetadata(dir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}

	data := buildTemplateData("testproject", "testauthor", meta, k)

	opts := &UpgradeOptions{
		ProjectDir: dir,
		Kit:        k,
		Meta:       meta,
		Data:       data,
		Version:    "0.2.0",
	}

	plans, err := PlanUpgrade(opts)
	if err != nil {
		t.Fatalf("PlanUpgrade: %v", err)
	}

	found := false
	for _, p := range plans {
		if p.DstPath == "docs/TODO.md" {
			found = true
			if p.Action != ActionCreate {
				t.Errorf("docs/TODO.md action = %s, want create", p.Action)
			}
		}
	}
	if !found {
		t.Error("docs/TODO.md not in plan")
	}
}

// --- ApplyUpgrade tests ---

func TestApplyUpgradeWritesNewFiles(t *testing.T) {
	dir := scaffoldProject(t, "original", "bare", []string{"claude"})

	// Delete a file.
	os.Remove(filepath.Join(dir, "docs", "TODO.md"))

	k := mustGetKit(t, "original")
	meta, err := ReadMetadata(dir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}

	data := buildTemplateData("testproject", "testauthor", meta, k)

	opts := &UpgradeOptions{
		ProjectDir: dir,
		Kit:        k,
		Meta:       meta,
		Data:       data,
		Version:    "0.2.0",
	}

	plans, err := PlanUpgrade(opts)
	if err != nil {
		t.Fatalf("PlanUpgrade: %v", err)
	}

	if err := ApplyUpgrade(opts, plans); err != nil {
		t.Fatalf("ApplyUpgrade: %v", err)
	}

	// File should be recreated.
	fileExists(t, filepath.Join(dir, "docs", "TODO.md"))

	// Metadata version should be updated.
	updated, err := ReadMetadata(dir)
	if err != nil {
		t.Fatalf("ReadMetadata after upgrade: %v", err)
	}
	if updated.Version != "0.2.0" {
		t.Errorf("Version = %q, want %q", updated.Version, "0.2.0")
	}
}

func TestApplyUpgradePreservesUserModified(t *testing.T) {
	dir := scaffoldProject(t, "original", "bare", []string{"claude"})

	// Modify a file.
	claudePath := filepath.Join(dir, "CLAUDE.md")
	customContent := "my custom content\n"
	if err := os.WriteFile(claudePath, []byte(customContent), 0o644); err != nil {
		t.Fatal(err)
	}

	k := mustGetKit(t, "original")
	meta, err := ReadMetadata(dir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}

	data := buildTemplateData("testproject", "testauthor", meta, k)

	opts := &UpgradeOptions{
		ProjectDir: dir,
		Kit:        k,
		Meta:       meta,
		Data:       data,
		Version:    "0.2.0",
	}

	plans, err := PlanUpgrade(opts)
	if err != nil {
		t.Fatalf("PlanUpgrade: %v", err)
	}

	if err := ApplyUpgrade(opts, plans); err != nil {
		t.Fatalf("ApplyUpgrade: %v", err)
	}

	// User-modified file should be preserved.
	got := readFile(t, claudePath)
	if got != customContent {
		t.Errorf("CLAUDE.md was overwritten without --force")
	}
}

func TestApplyUpgradeForceOverwrites(t *testing.T) {
	dir := scaffoldProject(t, "original", "bare", []string{"claude"})

	// Modify a file.
	claudePath := filepath.Join(dir, "CLAUDE.md")
	if err := os.WriteFile(claudePath, []byte("user content"), 0o644); err != nil {
		t.Fatal(err)
	}

	k := mustGetKit(t, "original")
	meta, err := ReadMetadata(dir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}

	data := buildTemplateData("testproject", "testauthor", meta, k)

	opts := &UpgradeOptions{
		ProjectDir: dir,
		Kit:        k,
		Meta:       meta,
		Data:       data,
		Force:      true,
		Version:    "0.2.0",
	}

	plans, err := PlanUpgrade(opts)
	if err != nil {
		t.Fatalf("PlanUpgrade: %v", err)
	}

	if err := ApplyUpgrade(opts, plans); err != nil {
		t.Fatalf("ApplyUpgrade: %v", err)
	}

	// File should be overwritten with template content.
	got := readFile(t, claudePath)
	if got == "user content" {
		t.Error("--force did not overwrite user-modified file")
	}
	if !strings.Contains(got, "testproject") {
		t.Error("overwritten CLAUDE.md missing project name")
	}
}

func TestApplyUpgradeBeadsKit(t *testing.T) {
	dir := scaffoldProject(t, "beads", "go", []string{"claude"})

	// Delete a beads command file.
	os.Remove(filepath.Join(dir, ".claude", "commands", "feature.md"))

	k := mustGetKit(t, "beads")
	meta, err := ReadMetadata(dir)
	if err != nil {
		t.Fatalf("ReadMetadata: %v", err)
	}

	data := buildTemplateData("testproject", "testauthor", meta, k)

	opts := &UpgradeOptions{
		ProjectDir: dir,
		Kit:        k,
		Meta:       meta,
		Data:       data,
		Version:    "0.2.0",
	}

	plans, err := PlanUpgrade(opts)
	if err != nil {
		t.Fatalf("PlanUpgrade: %v", err)
	}

	if err := ApplyUpgrade(opts, plans); err != nil {
		t.Fatalf("ApplyUpgrade: %v", err)
	}

	// Deleted file should be recreated.
	fileExists(t, filepath.Join(dir, ".claude", "commands", "feature.md"))
}

// --- FileAction.String() ---

func TestFileActionString(t *testing.T) {
	tests := []struct {
		action FileAction
		want   string
	}{
		{ActionUnchanged, "unchanged"},
		{ActionUpdate, "update"},
		{ActionCreate, "create"},
		{ActionSkip, "skip (user-modified)"},
		{FileAction(99), "unknown"},
	}
	for _, tt := range tests {
		if got := tt.action.String(); got != tt.want {
			t.Errorf("FileAction(%d).String() = %q, want %q", tt.action, got, tt.want)
		}
	}
}

// --- DryRun with metadata ---

func TestDryRunDoesNotWriteMetadata(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "dryrun")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("dryrun"),
		WithProjectDir(dir),
		WithAuthor("test"),
		WithTechStack("bare"),
		WithGitInit(false),
		WithDryRun(true),
		WithVersion("0.1.0"),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// Neither the directory nor metadata file should exist.
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("dry run should not create project directory")
	}
}

// buildTemplateData is a test helper that constructs TemplateData from metadata.
// It uses time.Now() to match what scaffold.Run() does during scaffolding.
func buildTemplateData(projectName, author string, meta *Metadata, k kit.Kit) *TemplateData {
	now := time.Now()
	return &TemplateData{
		ProjectName: projectName,
		Author:      author,
		TechStack:   meta.Stack,
		Date:        now.Format("2006-01-02"),
		Year:        now.Format("2006"),
		GoModule:    "github.com/" + author + "/" + projectName,
		Tools:       meta.Tools,
		UseBeads:    k.Name() == "beads",
	}
}
