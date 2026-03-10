package scaffold

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jtieri/mold/templates"
)

func testData(stack string, beads bool) *TemplateData {
	return &TemplateData{
		ProjectName: "test-project",
		Author:      "Test Author",
		Description: "A test project",
		TechStack:   stack,
		Date:        "2026-03-09",
		Year:        "2026",
		GoModule:    "github.com/test/project",
		Tools:       []string{"claude"},
		UseBeads:    beads,
	}
}

func TestRenderTemplateGo(t *testing.T) {
	data := testData("go", false)
	out, err := RenderTemplate(templates.FS, "original/CLAUDE.md.tmpl", data)
	if err != nil {
		t.Fatalf("RenderTemplate() error = %v", err)
	}
	s := string(out)
	if !strings.Contains(s, "test-project") {
		t.Error("output missing project name")
	}
	if !strings.Contains(s, "go build") {
		t.Error("output missing go build command")
	}
	if !strings.Contains(s, "go test") {
		t.Error("output missing go test command")
	}
	if !strings.Contains(s, "Uber Go Style Guide") {
		t.Error("output missing Go conventions")
	}
}

func TestRenderTemplateRust(t *testing.T) {
	data := testData("rust", false)
	out, err := RenderTemplate(templates.FS, "original/CLAUDE.md.tmpl", data)
	if err != nil {
		t.Fatalf("RenderTemplate() error = %v", err)
	}
	s := string(out)
	if !strings.Contains(s, "cargo build") {
		t.Error("output missing cargo build")
	}
	if !strings.Contains(s, "rustfmt") {
		t.Error("output missing rustfmt convention")
	}
}

func TestRenderTemplateNext(t *testing.T) {
	data := testData("next", false)
	out, err := RenderTemplate(templates.FS, "original/CLAUDE.md.tmpl", data)
	if err != nil {
		t.Fatalf("RenderTemplate() error = %v", err)
	}
	s := string(out)
	if !strings.Contains(s, "npm run dev") {
		t.Error("output missing npm run dev")
	}
	if !strings.Contains(s, "PascalCase") {
		t.Error("output missing Next.js conventions")
	}
}

func TestRenderTemplateBare(t *testing.T) {
	data := testData("bare", false)
	out, err := RenderTemplate(templates.FS, "original/CLAUDE.md.tmpl", data)
	if err != nil {
		t.Fatalf("RenderTemplate() error = %v", err)
	}
	s := string(out)
	if !strings.Contains(s, "Define your stack here") {
		t.Error("output missing bare stack placeholder")
	}
}

func TestRenderTemplateBeads(t *testing.T) {
	data := testData("go", true)
	out, err := RenderTemplate(templates.FS, "beads/CLAUDE.md.tmpl", data)
	if err != nil {
		t.Fatalf("RenderTemplate() error = %v", err)
	}
	s := string(out)
	if !strings.Contains(s, "Beads") {
		t.Error("output missing Beads section")
	}
	if !strings.Contains(s, "bd ready") {
		t.Error("output missing bd ready command")
	}
	if strings.Contains(s, "TODO.md") {
		t.Error("beads template should not reference TODO.md")
	}
}

func TestRenderSettingsJSON(t *testing.T) {
	tests := []struct {
		stack    string
		contains string
	}{
		{"go", "go build"},
		{"rust", "cargo"},
		{"next", "npm run"},
		{"bare", "make"},
	}
	for _, tt := range tests {
		t.Run(tt.stack, func(t *testing.T) {
			data := testData(tt.stack, false)
			out, err := RenderTemplate(templates.FS, "original/settings.json.tmpl", data)
			if err != nil {
				t.Fatalf("RenderTemplate() error = %v", err)
			}
			if !strings.Contains(string(out), tt.contains) {
				t.Errorf("settings.json for %s missing %q", tt.stack, tt.contains)
			}
		})
	}
}

func TestRenderSettingsJSONMCPServers(t *testing.T) {
	stacks := []string{"go", "rust", "next", "bare"}
	for _, stack := range stacks {
		t.Run("original/"+stack, func(t *testing.T) {
			data := testData(stack, false)
			out, err := RenderTemplate(templates.FS, "original/settings.json.tmpl", data)
			if err != nil {
				t.Fatalf("RenderTemplate() error = %v", err)
			}
			s := string(out)
			if !strings.Contains(s, `"mcpServers"`) {
				t.Error("settings.json missing mcpServers key")
			}
			if !strings.Contains(s, `"context7"`) {
				t.Error("settings.json missing context7 server")
			}
			if !strings.Contains(s, `@upstash/context7-mcp@latest`) {
				t.Error("settings.json missing context7 package reference")
			}
		})
	}
}

func TestRenderRepomixIgnore(t *testing.T) {
	tests := []struct {
		stack    string
		contains []string
	}{
		{"go", []string{"node_modules/", ".git/", "*.exe", "*.test"}},
		{"rust", []string{"node_modules/", ".git/", "target/", "*.rlib"}},
		{"next", []string{"node_modules/", ".git/", ".next/", ".vercel/"}},
		{"bare", []string{"node_modules/", ".git/", "dist/", "vendor/"}},
	}
	for _, tt := range tests {
		t.Run("original/"+tt.stack, func(t *testing.T) {
			data := testData(tt.stack, false)
			out, err := RenderTemplate(templates.FS, "original/.repomixignore.tmpl", data)
			if err != nil {
				t.Fatalf("RenderTemplate() error = %v", err)
			}
			s := string(out)
			for _, want := range tt.contains {
				if !strings.Contains(s, want) {
					t.Errorf(".repomixignore for %s missing %q", tt.stack, want)
				}
			}
		})
		t.Run("beads/"+tt.stack, func(t *testing.T) {
			data := testData(tt.stack, true)
			out, err := RenderTemplate(templates.FS, "beads/.repomixignore.tmpl", data)
			if err != nil {
				t.Fatalf("RenderTemplate() error = %v", err)
			}
			s := string(out)
			for _, want := range tt.contains {
				if !strings.Contains(s, want) {
					t.Errorf(".repomixignore for %s missing %q", tt.stack, want)
				}
			}
		})
	}
}

func TestRenderRepomixConfigJSON(t *testing.T) {
	// repomix.config.json is static (not a template), but verify it's valid JSON
	for _, kit := range []string{"original", "beads"} {
		t.Run(kit, func(t *testing.T) {
			content, err := fs.ReadFile(templates.FS, kit+"/repomix.config.json.tmpl")
			if err != nil {
				t.Fatalf("reading repomix.config.json.tmpl: %v", err)
			}
			var parsed map[string]interface{}
			if err := json.Unmarshal(content, &parsed); err != nil {
				t.Fatalf("repomix.config.json is not valid JSON: %v", err)
			}
			if _, ok := parsed["output"]; !ok {
				t.Error("repomix.config.json missing 'output' key")
			}
			if _, ok := parsed["ignore"]; !ok {
				t.Error("repomix.config.json missing 'ignore' key")
			}
		})
	}
}

func TestRenderTestCommandTemplate(t *testing.T) {
	tests := []struct {
		stack    string
		contains string
	}{
		{"go", "go test -race -v ./..."},
		{"rust", "cargo test"},
		{"next", "npm test"},
		{"bare", "Find and run the project's test command."},
	}
	for _, tt := range tests {
		t.Run(tt.stack, func(t *testing.T) {
			data := testData(tt.stack, false)
			out, err := RenderTemplate(templates.FS, "original/commands/test.md.tmpl", data)
			if err != nil {
				t.Fatalf("RenderTemplate() error = %v", err)
			}
			if !strings.Contains(string(out), tt.contains) {
				t.Errorf("test command for %s missing %q, got:\n%s", tt.stack, tt.contains, string(out))
			}
		})
	}
}

func TestRenderSettingsJSONHooks(t *testing.T) {
	tests := []struct {
		stack       string
		wantHooks   bool
		containsCmd string
	}{
		{"go", true, "gofmt -w $FILEPATH"},
		{"rust", true, "rustfmt $FILEPATH"},
		{"next", true, "npx prettier --write $FILEPATH"},
		{"bare", false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.stack, func(t *testing.T) {
			data := testData(tt.stack, false)
			out, err := RenderTemplate(templates.FS, "original/settings.json.tmpl", data)
			if err != nil {
				t.Fatalf("RenderTemplate() error = %v", err)
			}
			s := string(out)
			hasHooks := strings.Contains(s, `"hooks"`)
			if hasHooks != tt.wantHooks {
				t.Errorf("settings.json for %s: hooks present = %v, want %v\n%s", tt.stack, hasHooks, tt.wantHooks, s)
			}
			if tt.wantHooks && !strings.Contains(s, tt.containsCmd) {
				t.Errorf("settings.json for %s missing hook command %q", tt.stack, tt.containsCmd)
			}
			if tt.wantHooks && !strings.Contains(s, `"PostToolUse"`) {
				t.Errorf("settings.json for %s missing PostToolUse hook type", tt.stack)
			}
			if tt.wantHooks && !strings.Contains(s, `"Write|Edit"`) {
				t.Errorf("settings.json for %s missing Write|Edit matcher", tt.stack)
			}
		})
	}
}

func TestRenderSettingsJSONIsValidJSON(t *testing.T) {
	stacks := []string{"go", "rust", "next", "bare"}
	for _, stack := range stacks {
		t.Run(stack, func(t *testing.T) {
			data := testData(stack, false)
			out, err := RenderTemplate(templates.FS, "original/settings.json.tmpl", data)
			if err != nil {
				t.Fatalf("RenderTemplate() error = %v", err)
			}
			var parsed map[string]interface{}
			if err := json.Unmarshal(out, &parsed); err != nil {
				t.Fatalf("settings.json for %s is not valid JSON: %v\nContent:\n%s", stack, err, string(out))
			}
		})
	}
}

func TestRenderSettingsJSONBeads(t *testing.T) {
	data := testData("go", true)
	out, err := RenderTemplate(templates.FS, "beads/settings.json.tmpl", data)
	if err != nil {
		t.Fatalf("RenderTemplate() error = %v", err)
	}
	if !strings.Contains(string(out), "bd") {
		t.Error("beads settings.json missing bd permission")
	}
}

func TestRenderAIReviewWorkflowOriginal(t *testing.T) {
	data := testData("go", false)
	out, err := RenderTemplate(templates.FS, "original/.github/workflows/ai-review.yml.tmpl", data)
	if err != nil {
		t.Fatalf("RenderTemplate() error = %v", err)
	}
	s := string(out)

	// Verify key YAML content
	expected := []string{
		"name: AI Code Review",
		"pull_request:",
		"anthropics/claude-code-action@beta",
		"secrets.ANTHROPIC_API_KEY",
		"${{",
		"direct_prompt:",
		"Security vulnerabilities",
	}
	for _, want := range expected {
		if !strings.Contains(s, want) {
			t.Errorf("ai-review.yml missing %q, got:\n%s", want, s)
		}
	}

	// Verify the secrets reference renders correctly with GitHub Actions ${{ }} syntax
	if !strings.Contains(s, "${{ secrets.ANTHROPIC_API_KEY }}") {
		t.Errorf("ai-review.yml has incorrect secrets escaping, got:\n%s", s)
	}
}

func TestRenderAIReviewWorkflowBeads(t *testing.T) {
	data := testData("go", true)
	out, err := RenderTemplate(templates.FS, "beads/.github/workflows/ai-review.yml.tmpl", data)
	if err != nil {
		t.Fatalf("RenderTemplate() error = %v", err)
	}
	s := string(out)

	if !strings.Contains(s, "anthropics/claude-code-action@beta") {
		t.Error("beads ai-review.yml missing claude-code-action reference")
	}
	if !strings.Contains(s, "${{ secrets.ANTHROPIC_API_KEY }}") {
		t.Errorf("beads ai-review.yml has incorrect secrets escaping, got:\n%s", s)
	}
}

func TestRenderArchitectureMDAllStacks(t *testing.T) {
	tests := []struct {
		stack    string
		contains []string
	}{
		{"go", []string{
			"# Architecture:",
			"cmd/",
			"internal/",
			"go.mod",
			"Table-driven tests",
			"make build",
			"Error wrapping",
		}},
		{"rust", []string{
			"# Architecture:",
			"main.rs",
			"Cargo.toml",
			"cargo build",
			"clippy",
			"thiserror",
		}},
		{"next", []string{
			"# Architecture:",
			"app/",
			"components/",
			"hooks/",
			"npm run dev",
			"App Router",
			"Server Components",
			"Tailwind",
		}},
		{"bare", []string{
			"# Architecture:",
			"src/",
			"tests/",
			"make build",
		}},
	}

	for _, tt := range tests {
		t.Run("original/"+tt.stack, func(t *testing.T) {
			data := testData(tt.stack, false)
			out, err := RenderTemplate(templates.FS, "original/ARCHITECTURE.md.tmpl", data)
			if err != nil {
				t.Fatalf("RenderTemplate() error = %v", err)
			}
			s := string(out)
			for _, want := range tt.contains {
				if !strings.Contains(s, want) {
					t.Errorf("ARCHITECTURE.md for %s missing %q", tt.stack, want)
				}
			}
		})
		t.Run("beads/"+tt.stack, func(t *testing.T) {
			data := testData(tt.stack, true)
			out, err := RenderTemplate(templates.FS, "beads/ARCHITECTURE.md.tmpl", data)
			if err != nil {
				t.Fatalf("RenderTemplate() error = %v", err)
			}
			s := string(out)
			for _, want := range tt.contains {
				if !strings.Contains(s, want) {
					t.Errorf("ARCHITECTURE.md for %s missing %q", tt.stack, want)
				}
			}
		})
	}
}

func TestRenderArchitectureMDProjectName(t *testing.T) {
	data := testData("go", false)
	out, err := RenderTemplate(templates.FS, "original/ARCHITECTURE.md.tmpl", data)
	if err != nil {
		t.Fatalf("RenderTemplate() error = %v", err)
	}
	s := string(out)
	if !strings.Contains(s, "test-project") {
		t.Error("ARCHITECTURE.md missing project name")
	}
	if !strings.Contains(s, "A test project") {
		t.Error("ARCHITECTURE.md missing project description")
	}
}

func TestRenderArchitectureMDSections(t *testing.T) {
	data := testData("go", false)
	out, err := RenderTemplate(templates.FS, "original/ARCHITECTURE.md.tmpl", data)
	if err != nil {
		t.Fatalf("RenderTemplate() error = %v", err)
	}
	s := string(out)

	sections := []string{
		"## Overview",
		"## Directory Structure",
		"## Key Abstractions",
		"## Data Flow",
		"## Technology Decisions",
		"## Build & Deployment",
	}
	for _, section := range sections {
		if !strings.Contains(s, section) {
			t.Errorf("ARCHITECTURE.md missing section %q", section)
		}
	}
}

func TestRenderToFile(t *testing.T) {
	dir := t.TempDir()
	data := testData("go", false)
	outPath := filepath.Join(dir, "sub", "CLAUDE.md")

	if err := RenderToFile(templates.FS, "original/CLAUDE.md.tmpl", data, outPath); err != nil {
		t.Fatalf("RenderToFile() error = %v", err)
	}

	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("reading output file: %v", err)
	}
	if !strings.Contains(string(content), "test-project") {
		t.Error("output file missing project name")
	}
}
