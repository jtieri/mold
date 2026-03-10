package doctor

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
)

// Status represents the outcome of a single health check.
type Status int

const (
	StatusOK Status = iota
	StatusWarn
	StatusFail
)

// String returns the display label for a Status.
func (s Status) String() string {
	switch s {
	case StatusOK:
		return "OK"
	case StatusWarn:
		return "WARN"
	case StatusFail:
		return "FAIL"
	default:
		return "UNKNOWN"
	}
}

// Check holds the result of a single health check.
type Check struct {
	Name    string
	Status  Status
	Message string
}

// CheckFunc is a function that inspects a directory and returns a Check.
type CheckFunc func(dir string) Check

// RunChecks runs all applicable health checks against dir and returns results.
func RunChecks(dir string) []Check {
	checks := coreChecks()

	// Add beads-specific checks if beads kit is detected.
	if isBeadsProject(dir) {
		checks = append(checks, beadsChecks()...)
	}

	// Add tool-specific file checks.
	checks = append(checks, toolFileChecks(dir)...)

	results := make([]Check, 0, len(checks))
	for _, fn := range checks {
		results = append(results, fn(dir))
	}
	return results
}

// coreChecks returns the checks that apply to every project.
func coreChecks() []CheckFunc {
	return []CheckFunc{
		checkClaudeMD,
		checkClaudeSettings,
		checkGitRepo,
		checkGitignore,
	}
}

// beadsChecks returns checks specific to the beads kit.
func beadsChecks() []CheckFunc {
	return []CheckFunc{
		checkBeadsCLI,
		checkBeadsCommands,
	}
}

// isBeadsProject returns true if the project appears to use the beads kit.
// We detect this by looking for .claude/commands/ directory which is unique to
// the beads kit, or by finding beads-related files.
func isBeadsProject(dir string) bool {
	commandsDir := filepath.Join(dir, ".claude", "commands")
	info, err := os.Stat(commandsDir)
	return err == nil && info.IsDir()
}

// --- Core checks ---

func checkClaudeMD(dir string) Check {
	path := filepath.Join(dir, "CLAUDE.md")
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return Check{
			Name:    "CLAUDE.md",
			Status:  StatusFail,
			Message: "CLAUDE.md not found -- run 'mold new' to create one",
		}
	}
	if err != nil {
		return Check{
			Name:    "CLAUDE.md",
			Status:  StatusFail,
			Message: "cannot read CLAUDE.md: " + err.Error(),
		}
	}
	if info.Size() == 0 {
		return Check{
			Name:    "CLAUDE.md",
			Status:  StatusFail,
			Message: "CLAUDE.md is empty -- add project instructions",
		}
	}
	return Check{
		Name:    "CLAUDE.md",
		Status:  StatusOK,
		Message: "CLAUDE.md exists and is non-empty",
	}
}

func checkClaudeSettings(dir string) Check {
	path := filepath.Join(dir, ".claude", "settings.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Check{
			Name:    ".claude/settings.json",
			Status:  StatusFail,
			Message: ".claude/settings.json not found",
		}
	}
	if err != nil {
		return Check{
			Name:    ".claude/settings.json",
			Status:  StatusFail,
			Message: "cannot read .claude/settings.json: " + err.Error(),
		}
	}
	if !json.Valid(data) {
		return Check{
			Name:    ".claude/settings.json",
			Status:  StatusFail,
			Message: ".claude/settings.json contains invalid JSON",
		}
	}
	return Check{
		Name:    ".claude/settings.json",
		Status:  StatusOK,
		Message: ".claude/settings.json exists and is valid JSON",
	}
}

func checkGitRepo(dir string) Check {
	path := filepath.Join(dir, ".git")
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return Check{
			Name:    "Git repository",
			Status:  StatusFail,
			Message: ".git directory not found -- run 'git init'",
		}
	}
	if err != nil || !info.IsDir() {
		return Check{
			Name:    "Git repository",
			Status:  StatusFail,
			Message: ".git is not a valid directory",
		}
	}
	return Check{
		Name:    "Git repository",
		Status:  StatusOK,
		Message: "Git repository initialized",
	}
}

func checkGitignore(dir string) Check {
	path := filepath.Join(dir, ".gitignore")
	_, err := os.Stat(path)
	if os.IsNotExist(err) {
		return Check{
			Name:    ".gitignore",
			Status:  StatusWarn,
			Message: ".gitignore not found -- consider adding one",
		}
	}
	if err != nil {
		return Check{
			Name:    ".gitignore",
			Status:  StatusWarn,
			Message: "cannot read .gitignore: " + err.Error(),
		}
	}
	return Check{
		Name:    ".gitignore",
		Status:  StatusOK,
		Message: ".gitignore exists",
	}
}

// --- Beads-specific checks ---

func checkBeadsCLI(dir string) Check {
	_, err := exec.LookPath("bd")
	if err != nil {
		return Check{
			Name:    "Beads CLI",
			Status:  StatusWarn,
			Message: "bd command not found in PATH -- install: go install github.com/beads-ai/beads-cli/cmd/bd@latest",
		}
	}
	return Check{
		Name:    "Beads CLI",
		Status:  StatusOK,
		Message: "Beads CLI (bd) found in PATH",
	}
}

func checkBeadsCommands(dir string) Check {
	commandsDir := filepath.Join(dir, ".claude", "commands")
	entries, err := os.ReadDir(commandsDir)
	if err != nil {
		return Check{
			Name:    ".claude/commands/",
			Status:  StatusFail,
			Message: "cannot read .claude/commands/: " + err.Error(),
		}
	}

	// Count .md files.
	count := 0
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".md" {
			count++
		}
	}

	if count == 0 {
		return Check{
			Name:    ".claude/commands/",
			Status:  StatusWarn,
			Message: ".claude/commands/ exists but has no command files",
		}
	}
	return Check{
		Name:    ".claude/commands/",
		Status:  StatusOK,
		Message: ".claude/commands/ has " + itoa(count) + " command files",
	}
}

// --- Tool-specific file checks ---

// toolFile maps a file path (relative to project root) to a descriptive name.
type toolFile struct {
	Path string
	Name string
}

// knownToolFiles lists tool-specific config files that may be present.
var knownToolFiles = []toolFile{
	{".cursorrules", "Cursor rules"},
	{".clinerules", "Cline rules"},
	{".windsurfrules", "Windsurf rules"},
	{".github/copilot-instructions.md", "GitHub Copilot instructions"},
	{".aider.conf.yml", "Aider config"},
	{".aiderignore", "Aider ignore"},
	{"AGENTS.md", "OpenAI Codex AGENTS.md"},
	{"GEMINI.md", "Gemini instructions"},
}

// toolFileChecks returns check functions for tool-specific files that exist in dir.
// Only files that are present are checked (non-empty validation).
func toolFileChecks(dir string) []CheckFunc {
	var fns []CheckFunc
	for _, tf := range knownToolFiles {
		tf := tf // capture for closure
		path := filepath.Join(dir, tf.Path)
		if _, err := os.Stat(path); err == nil {
			fns = append(fns, func(dir string) Check {
				return checkToolFile(dir, tf.Path, tf.Name)
			})
		}
	}
	return fns
}

func checkToolFile(dir, relPath, name string) Check {
	path := filepath.Join(dir, relPath)
	info, err := os.Stat(path)
	if err != nil {
		return Check{
			Name:    name,
			Status:  StatusWarn,
			Message: name + " cannot be read: " + err.Error(),
		}
	}
	if info.Size() == 0 {
		return Check{
			Name:    name,
			Status:  StatusWarn,
			Message: name + " (" + relPath + ") is empty",
		}
	}
	return Check{
		Name:    name,
		Status:  StatusOK,
		Message: name + " (" + relPath + ") exists and is non-empty",
	}
}

// itoa is a minimal int-to-string helper to avoid importing strconv.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

// Summary counts the results by status.
func Summary(checks []Check) (ok, warn, fail int) {
	for _, c := range checks {
		switch c.Status {
		case StatusOK:
			ok++
		case StatusWarn:
			warn++
		case StatusFail:
			fail++
		}
	}
	return
}
