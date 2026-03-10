package doctor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEmptyDirectory(t *testing.T) {
	dir := t.TempDir()
	checks := RunChecks(dir)

	statuses := checkMap(checks)

	if s, ok := statuses["CLAUDE.md"]; !ok || s != StatusFail {
		t.Errorf("CLAUDE.md check: got %v, want FAIL", s)
	}
	if s, ok := statuses[".claude/settings.json"]; !ok || s != StatusFail {
		t.Errorf(".claude/settings.json check: got %v, want FAIL", s)
	}
	if s, ok := statuses["Git repository"]; !ok || s != StatusFail {
		t.Errorf("Git repository check: got %v, want FAIL", s)
	}
	if s, ok := statuses[".gitignore"]; !ok || s != StatusWarn {
		t.Errorf(".gitignore check: got %v, want WARN", s)
	}
}

func TestClaudeMDExists(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "CLAUDE.md", "# Project Instructions\n")

	checks := RunChecks(dir)
	statuses := checkMap(checks)

	if s := statuses["CLAUDE.md"]; s != StatusOK {
		t.Errorf("CLAUDE.md check: got %v, want OK", s)
	}
}

func TestClaudeMDEmpty(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "CLAUDE.md", "")

	checks := RunChecks(dir)
	statuses := checkMap(checks)

	if s := statuses["CLAUDE.md"]; s != StatusFail {
		t.Errorf("CLAUDE.md check: got %v, want FAIL (empty file)", s)
	}
}

func TestValidSettingsJSON(t *testing.T) {
	dir := t.TempDir()
	mkdirAll(t, dir, ".claude")
	writeFile(t, dir, ".claude/settings.json", `{"permissions":{"allow":[]}}`)

	checks := RunChecks(dir)
	statuses := checkMap(checks)

	if s := statuses[".claude/settings.json"]; s != StatusOK {
		t.Errorf(".claude/settings.json check: got %v, want OK", s)
	}
}

func TestInvalidSettingsJSON(t *testing.T) {
	dir := t.TempDir()
	mkdirAll(t, dir, ".claude")
	writeFile(t, dir, ".claude/settings.json", `{invalid json}`)

	checks := RunChecks(dir)
	statuses := checkMap(checks)

	if s := statuses[".claude/settings.json"]; s != StatusFail {
		t.Errorf(".claude/settings.json check: got %v, want FAIL", s)
	}
}

func TestGitRepoExists(t *testing.T) {
	dir := t.TempDir()
	mkdirAll(t, dir, ".git")

	checks := RunChecks(dir)
	statuses := checkMap(checks)

	if s := statuses["Git repository"]; s != StatusOK {
		t.Errorf("Git repository check: got %v, want OK", s)
	}
}

func TestGitignoreExists(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".gitignore", "bin/\n")

	checks := RunChecks(dir)
	statuses := checkMap(checks)

	if s := statuses[".gitignore"]; s != StatusOK {
		t.Errorf(".gitignore check: got %v, want OK", s)
	}
}

func TestFullScaffoldedProject(t *testing.T) {
	dir := t.TempDir()

	// Create all expected files for a fully scaffolded project.
	writeFile(t, dir, "CLAUDE.md", "# Project\nInstructions here.\n")
	mkdirAll(t, dir, ".claude")
	writeFile(t, dir, ".claude/settings.json", `{"permissions":{"allow":[]}}`)
	mkdirAll(t, dir, ".git")
	writeFile(t, dir, ".gitignore", "bin/\n")

	checks := RunChecks(dir)
	_, warn, fail := Summary(checks)

	if fail != 0 {
		t.Errorf("full project: got %d failures, want 0", fail)
		for _, c := range checks {
			if c.Status == StatusFail {
				t.Logf("  FAIL: %s -- %s", c.Name, c.Message)
			}
		}
	}
	if warn != 0 {
		t.Errorf("full project: got %d warnings, want 0", warn)
		for _, c := range checks {
			if c.Status == StatusWarn {
				t.Logf("  WARN: %s -- %s", c.Name, c.Message)
			}
		}
	}
}

func TestBeadsProjectDetection(t *testing.T) {
	dir := t.TempDir()
	mkdirAll(t, dir, ".claude", "commands")

	// Write some command files.
	writeFile(t, dir, ".claude/commands/feature.md", "feature command")
	writeFile(t, dir, ".claude/commands/review.md", "review command")

	if !isBeadsProject(dir) {
		t.Error("expected beads project detection with .claude/commands/")
	}

	checks := RunChecks(dir)
	statuses := checkMap(checks)

	if _, ok := statuses[".claude/commands/"]; !ok {
		t.Error("beads commands check not present")
	}
	if s := statuses[".claude/commands/"]; s != StatusOK {
		t.Errorf(".claude/commands/ check: got %v, want OK", s)
	}
}

func TestBeadsCommandsEmpty(t *testing.T) {
	dir := t.TempDir()
	mkdirAll(t, dir, ".claude", "commands")

	checks := RunChecks(dir)
	statuses := checkMap(checks)

	if s := statuses[".claude/commands/"]; s != StatusWarn {
		t.Errorf(".claude/commands/ check: got %v, want WARN (no files)", s)
	}
}

func TestToolFileNonEmpty(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".cursorrules", "some rules here")

	checks := RunChecks(dir)
	statuses := checkMap(checks)

	if s, ok := statuses["Cursor rules"]; !ok || s != StatusOK {
		t.Errorf("Cursor rules check: got %v, want OK", s)
	}
}

func TestToolFileEmpty(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".cursorrules", "")

	checks := RunChecks(dir)
	statuses := checkMap(checks)

	if s, ok := statuses["Cursor rules"]; !ok || s != StatusWarn {
		t.Errorf("Cursor rules check: got %v, want WARN (empty)", s)
	}
}

func TestToolFileNotPresent(t *testing.T) {
	dir := t.TempDir()

	checks := RunChecks(dir)
	statuses := checkMap(checks)

	// Tool files that don't exist should not produce checks.
	if _, ok := statuses["Cursor rules"]; ok {
		t.Error("Cursor rules check should not be present when file does not exist")
	}
}

func TestSummary(t *testing.T) {
	checks := []Check{
		{Name: "a", Status: StatusOK, Message: "ok"},
		{Name: "b", Status: StatusOK, Message: "ok"},
		{Name: "c", Status: StatusWarn, Message: "warn"},
		{Name: "d", Status: StatusFail, Message: "fail"},
	}
	ok, warn, fail := Summary(checks)
	if ok != 2 {
		t.Errorf("ok = %d, want 2", ok)
	}
	if warn != 1 {
		t.Errorf("warn = %d, want 1", warn)
	}
	if fail != 1 {
		t.Errorf("fail = %d, want 1", fail)
	}
}

func TestStatusString(t *testing.T) {
	tests := []struct {
		s    Status
		want string
	}{
		{StatusOK, "OK"},
		{StatusWarn, "WARN"},
		{StatusFail, "FAIL"},
		{Status(99), "UNKNOWN"},
	}
	for _, tt := range tests {
		if got := tt.s.String(); got != tt.want {
			t.Errorf("Status(%d).String() = %q, want %q", tt.s, got, tt.want)
		}
	}
}

// --- helpers ---

// checkMap builds a name->status map from a slice of checks for easy lookup.
func checkMap(checks []Check) map[string]Status {
	m := make(map[string]Status, len(checks))
	for _, c := range checks {
		m[c.Name] = c.Status
	}
	return m
}

// writeFile creates a file with the given content under dir.
func writeFile(t *testing.T, dir, relPath, content string) {
	t.Helper()
	full := filepath.Join(dir, relPath)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// mkdirAll creates a directory hierarchy under dir.
func mkdirAll(t *testing.T, parts ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(parts...), 0o755); err != nil {
		t.Fatal(err)
	}
}
