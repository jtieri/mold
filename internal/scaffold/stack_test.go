package scaffold

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/jtieri/mold/internal/kit" // register kits via init()
)

// --- Go stack ---

func TestGoStackFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "go-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("go-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	fileExists(t, filepath.Join(dir, "go.mod"))
	fileExists(t, filepath.Join(dir, "main.go"))
	fileExists(t, filepath.Join(dir, "Makefile"))
	fileExists(t, filepath.Join(dir, ".gitignore"))
}

func TestGoStackGoModContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "go-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("go-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, "go.mod"))

	if !strings.Contains(content, "github.com/testauthor/go-project") {
		t.Errorf("go.mod missing correct module path, got:\n%s", content)
	}
	if !strings.Contains(content, "go 1.25") {
		t.Error("go.mod missing Go version")
	}
}

func TestGoStackMainGoContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "go-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("go-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, "main.go"))

	if !strings.Contains(content, "package main") {
		t.Error("main.go missing package main")
	}
	if !strings.Contains(content, "go-project") {
		t.Error("main.go missing project name")
	}
}

func TestGoStackMakefileContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "go-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("go-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, "Makefile"))

	for _, target := range []string{"build", "test", "lint", "vet"} {
		if !strings.Contains(content, target+":") {
			t.Errorf("Makefile missing %s target", target)
		}
	}
}

func TestGoStackGitignoreContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "go-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("go-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, ".gitignore"))

	for _, pattern := range []string{"bin/", "vendor/"} {
		if !strings.Contains(content, pattern) {
			t.Errorf(".gitignore missing %q", pattern)
		}
	}
}

// --- Rust stack ---

func TestRustStackFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "rust-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("rust-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("rust"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	fileExists(t, filepath.Join(dir, "Cargo.toml"))
	fileExists(t, filepath.Join(dir, "src", "main.rs"))
	fileExists(t, filepath.Join(dir, ".gitignore"))
}

func TestRustStackCargoTomlContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "rust-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("rust-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("rust"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, "Cargo.toml"))

	if !strings.Contains(content, `name = "rust-project"`) {
		t.Errorf("Cargo.toml missing project name, got:\n%s", content)
	}
	if !strings.Contains(content, "[package]") {
		t.Error("Cargo.toml missing [package] section")
	}
}

func TestRustStackMainRsContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "rust-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("rust-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("rust"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, "src", "main.rs"))

	if !strings.Contains(content, "fn main()") {
		t.Error("main.rs missing fn main()")
	}
	if !strings.Contains(content, "rust-project") {
		t.Error("main.rs missing project name")
	}
}

func TestRustStackGitignoreContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "rust-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("rust-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("rust"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, ".gitignore"))

	if !strings.Contains(content, "target/") {
		t.Error(".gitignore missing target/")
	}
}

// --- Next.js stack ---

func TestNextStackFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "next-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("next-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("next"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	fileExists(t, filepath.Join(dir, "package.json"))
	fileExists(t, filepath.Join(dir, "tsconfig.json"))
	fileExists(t, filepath.Join(dir, "next.config.ts"))
	fileExists(t, filepath.Join(dir, ".gitignore"))
}

func TestNextStackPackageJsonContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "next-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("next-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("next"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, "package.json"))

	if !strings.Contains(content, `"name": "next-project"`) {
		t.Errorf("package.json missing project name, got:\n%s", content)
	}
	if !strings.Contains(content, "next") {
		t.Error("package.json missing next dependency")
	}
	if !strings.Contains(content, "typescript") {
		t.Error("package.json missing typescript dependency")
	}
	if !strings.Contains(content, "tailwindcss") {
		t.Error("package.json missing tailwindcss dependency")
	}
}

func TestNextStackTsconfigContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "next-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("next-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("next"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, "tsconfig.json"))

	if !strings.Contains(content, "compilerOptions") {
		t.Error("tsconfig.json missing compilerOptions")
	}
	if !strings.Contains(content, `"strict": true`) {
		t.Error("tsconfig.json missing strict mode")
	}
}

func TestNextStackGitignoreContent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "next-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("next-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("next"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	content := readFile(t, filepath.Join(dir, ".gitignore"))

	for _, pattern := range []string{".next/", "node_modules/"} {
		if !strings.Contains(content, pattern) {
			t.Errorf(".gitignore missing %q", pattern)
		}
	}
}

// --- Bare stack ---

func TestBareStackNoExtraFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "bare-project")
	k := mustGetKit(t, "original")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("bare-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("bare"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// Kit files should exist
	fileExists(t, filepath.Join(dir, "CLAUDE.md"))
	fileExists(t, filepath.Join(dir, ".claude", "settings.json"))

	// Stack-specific files should NOT exist
	fileNotExists(t, filepath.Join(dir, "go.mod"))
	fileNotExists(t, filepath.Join(dir, "Cargo.toml"))
	fileNotExists(t, filepath.Join(dir, "package.json"))
}

// --- Stack files with beads kit ---

func TestGoStackWithBeadsKit(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "beads-go-project")
	k := mustGetKit(t, "beads")

	err := Run(context.Background(),
		WithKit(k),
		WithProjectName("beads-go-project"),
		WithProjectDir(dir),
		WithAuthor("testauthor"),
		WithTechStack("go"),
		WithGitInit(false),
	)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	// Kit files
	fileExists(t, filepath.Join(dir, "CLAUDE.md"))
	fileExists(t, filepath.Join(dir, ".claude", "settings.json"))
	fileExists(t, filepath.Join(dir, ".claude", "commands", "feature.md"))

	// Stack files
	fileExists(t, filepath.Join(dir, "go.mod"))
	fileExists(t, filepath.Join(dir, "main.go"))
	fileExists(t, filepath.Join(dir, "Makefile"))

	// Verify go.mod content
	content := readFile(t, filepath.Join(dir, "go.mod"))
	if !strings.Contains(content, "github.com/testauthor/beads-go-project") {
		t.Error("go.mod missing correct module path")
	}
}

// --- Template variable substitution ---

func TestStackTemplateVariableSubstitution(t *testing.T) {
	tests := []struct {
		name     string
		stack    string
		file     string
		contains []string
	}{
		{
			name:     "go module path uses author and project name",
			stack:    "go",
			file:     "go.mod",
			contains: []string{"github.com/myauthor/my-app"},
		},
		{
			name:     "rust cargo uses project name",
			stack:    "rust",
			file:     "Cargo.toml",
			contains: []string{`name = "my-app"`},
		},
		{
			name:     "next package.json uses project name",
			stack:    "next",
			file:     "package.json",
			contains: []string{`"name": "my-app"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "my-app")
			k := mustGetKit(t, "original")

			err := Run(context.Background(),
				WithKit(k),
				WithProjectName("my-app"),
				WithProjectDir(dir),
				WithAuthor("myauthor"),
				WithTechStack(tt.stack),
				WithGitInit(false),
			)
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}

			content := readFile(t, filepath.Join(dir, tt.file))
			for _, want := range tt.contains {
				if !strings.Contains(content, want) {
					t.Errorf("%s missing %q, got:\n%s", tt.file, want, content)
				}
			}
		})
	}
}

// --- StackFiles helper ---

func TestStackFilesFunction(t *testing.T) {
	tests := []struct {
		stack    string
		wantLen  int // minimum expected files
		wantNil  bool
		contains []string // expected DstPath values
	}{
		{"bare", 0, true, nil},
		{"", 0, true, nil},
		{"go", 4, false, []string{"go.mod", "main.go", "Makefile", ".gitignore"}},
		{"rust", 3, false, []string{"Cargo.toml", "src/main.rs", ".gitignore"}},
		{"next", 4, false, []string{"package.json", "tsconfig.json", "next.config.ts", ".gitignore"}},
	}

	for _, tt := range tests {
		t.Run("stack="+tt.stack, func(t *testing.T) {
			files := StackFiles(tt.stack)
			if tt.wantNil {
				if files != nil {
					t.Errorf("StackFiles(%q) = %v, want nil", tt.stack, files)
				}
				return
			}

			if len(files) < tt.wantLen {
				t.Errorf("StackFiles(%q) returned %d files, want at least %d", tt.stack, len(files), tt.wantLen)
			}

			dstPaths := make(map[string]bool)
			for _, f := range files {
				dstPaths[f.DstPath] = true
			}
			for _, want := range tt.contains {
				if !dstPaths[want] {
					t.Errorf("StackFiles(%q) missing DstPath %q, got %v", tt.stack, want, dstPaths)
				}
			}
		})
	}
}

// --- DryRun with stacks ---

func TestDryRunIncludesStackFiles(t *testing.T) {
	// DryRun should not error for any stack
	stacks := []string{"go", "rust", "next", "bare"}
	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "dryrun-"+stack)
			k := mustGetKit(t, "original")

			err := Run(context.Background(),
				WithKit(k),
				WithProjectName("dryrun-"+stack),
				WithProjectDir(dir),
				WithAuthor("testauthor"),
				WithTechStack(stack),
				WithGitInit(false),
				WithDryRun(true),
			)
			if err != nil {
				t.Fatalf("Run() with DryRun error = %v", err)
			}
		})
	}
}
