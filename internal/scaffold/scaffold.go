package scaffold

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/jtieri/mold/internal/kit"
	"github.com/jtieri/mold/templates"
)

// Options configures the scaffolding process.
type Options struct {
	Kit         kit.Kit
	ProjectName string
	ProjectDir  string
	Author      string
	Description string
	TechStack   string
	GitInit     bool
	Tools       []string
	DryRun      bool
	Version     string
	UseBeads    bool
}

// Option is a functional option for configuring scaffolding.
type Option func(*Options)

// WithKit sets the kit to use.
func WithKit(k kit.Kit) Option { return func(o *Options) { o.Kit = k } }

// WithProjectName sets the project name.
func WithProjectName(name string) Option { return func(o *Options) { o.ProjectName = name } }

// WithProjectDir sets the output directory.
func WithProjectDir(dir string) Option { return func(o *Options) { o.ProjectDir = dir } }

// WithAuthor sets the author name.
func WithAuthor(author string) Option { return func(o *Options) { o.Author = author } }

// WithDescription sets the project description.
func WithDescription(desc string) Option { return func(o *Options) { o.Description = desc } }

// WithTechStack sets the tech stack.
func WithTechStack(stack string) Option { return func(o *Options) { o.TechStack = stack } }

// WithGitInit controls whether to initialize a git repository.
func WithGitInit(init bool) Option { return func(o *Options) { o.GitInit = init } }

// WithTools sets which AI tool files to generate.
func WithTools(tools []string) Option { return func(o *Options) { o.Tools = tools } }

// WithDryRun enables dry-run mode.
func WithDryRun(dry bool) Option { return func(o *Options) { o.DryRun = dry } }

// WithVersion sets the mold version string for metadata.
func WithVersion(v string) Option { return func(o *Options) { o.Version = v } }

// WithUseBeads controls whether beads issue tracking is enabled.
func WithUseBeads(b bool) Option { return func(o *Options) { o.UseBeads = b } }

// Run executes the scaffolding process.
func Run(ctx context.Context, opts ...Option) error {
	o := &Options{
		TechStack: "bare",
		GitInit:   true,
		Tools:     []string{"claude"},
	}
	for _, fn := range opts {
		fn(o)
	}

	if o.Kit == nil {
		return fmt.Errorf("no kit specified")
	}
	if o.ProjectDir == "" {
		return fmt.Errorf("no project directory specified")
	}

	now := time.Now()
	data := &TemplateData{
		ProjectName: o.ProjectName,
		KitName:     o.Kit.Name(),
		Author:      o.Author,
		Description: o.Description,
		TechStack:   o.TechStack,
		Date:        now.Format("2006-01-02"),
		Year:        now.Format("2006"),
		GoModule:    fmt.Sprintf("github.com/%s/%s", o.Author, o.ProjectName),
		Tools:       o.Tools,
		UseBeads:    o.UseBeads,
	}

	if o.DryRun {
		return dryRun(o, data)
	}

	// Create project directory
	if err := os.MkdirAll(o.ProjectDir, 0o755); err != nil {
		return fmt.Errorf("creating project directory: %w", err)
	}

	// Render and write all template files
	for _, tf := range o.Kit.Files() {
		dst := filepath.Join(o.ProjectDir, tf.DstPath)
		if tf.IsTemplate {
			if err := RenderToFile(o.Kit.FS(), tf.SrcPath, data, dst); err != nil {
				return fmt.Errorf("rendering %s: %w", tf.DstPath, err)
			}
		} else {
			if err := copyStaticFile(o.Kit.FS(), tf.SrcPath, dst); err != nil {
				return fmt.Errorf("copying %s: %w", tf.DstPath, err)
			}
		}
		fmt.Printf("  create %s\n", tf.DstPath)
	}

	// Render stack-specific template files
	for _, tf := range StackFiles(o.TechStack) {
		dst := filepath.Join(o.ProjectDir, tf.DstPath)
		if tf.IsTemplate {
			if err := RenderToFile(templates.FS, tf.SrcPath, data, dst); err != nil {
				return fmt.Errorf("rendering stack file %s: %w", tf.DstPath, err)
			}
		} else {
			if err := copyStaticFile(templates.FS, tf.SrcPath, dst); err != nil {
				return fmt.Errorf("copying stack file %s: %w", tf.DstPath, err)
			}
		}
		fmt.Printf("  create %s\n", tf.DstPath)
	}

	// Render tool-specific template files
	for _, tf := range ToolFiles(o.Tools) {
		dst := filepath.Join(o.ProjectDir, tf.DstPath)
		if tf.IsTemplate {
			if err := RenderToFile(templates.FS, tf.SrcPath, data, dst); err != nil {
				return fmt.Errorf("rendering tool file %s: %w", tf.DstPath, err)
			}
		} else {
			if err := copyStaticFile(templates.FS, tf.SrcPath, dst); err != nil {
				return fmt.Errorf("copying tool file %s: %w", tf.DstPath, err)
			}
		}
		fmt.Printf("  create %s\n", tf.DstPath)
	}

	// Write project metadata (.mold.toml)
	meta := NewMetadata(o.Kit.Name(), o.TechStack, o.Version, o.Tools)
	if err := WriteMetadata(o.ProjectDir, meta); err != nil {
		return fmt.Errorf("writing metadata: %w", err)
	}
	fmt.Printf("  create %s\n", MetadataFile)

	// Git init
	if o.GitInit {
		if err := gitInit(ctx, o.ProjectDir); err != nil {
			return err
		}
	}

	// Post-install
	if fk, ok := o.Kit.(*kit.ForgeKit); ok {
		fk.SetUseBeads(o.UseBeads)
	}
	if err := o.Kit.PostInstall(ctx, o.ProjectDir); err != nil {
		return fmt.Errorf("post-install: %w", err)
	}

	// Git initial commit
	if o.GitInit {
		if err := gitInitialCommit(ctx, o.ProjectDir); err != nil {
			// Not fatal — project is still usable
			fmt.Fprintf(os.Stderr, "Warning: initial commit failed: %v\n", err)
		}
	}

	printSummary(o)
	return nil
}

func dryRun(o *Options, _ *TemplateData) error {
	fmt.Printf("Would create project '%s' in %s\n", o.ProjectName, o.ProjectDir)
	fmt.Printf("Kit: %s\n", o.Kit.Name())
	fmt.Printf("Stack: %s\n", o.TechStack)
	fmt.Printf("Tools: %s\n", strings.Join(o.Tools, ", "))
	fmt.Printf("Git init: %v\n", o.GitInit)
	fmt.Println("Files:")
	for _, tf := range o.Kit.Files() {
		fmt.Printf("  %s\n", tf.DstPath)
	}
	for _, tf := range StackFiles(o.TechStack) {
		fmt.Printf("  %s (stack)\n", tf.DstPath)
	}
	for _, tf := range ToolFiles(o.Tools) {
		fmt.Printf("  %s (tool)\n", tf.DstPath)
	}
	return nil
}

func copyStaticFile(fsys fs.FS, src, dst string) error {
	content, err := fs.ReadFile(fsys, src)
	if err != nil {
		return fmt.Errorf("reading %s: %w", src, err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return fmt.Errorf("creating directory for %s: %w", dst, err)
	}
	return os.WriteFile(dst, content, 0o644)
}

func gitInit(_ context.Context, dir string) error {
	cmd := exec.Command("git", "init")
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git init: %w", err)
	}
	return nil
}

func gitInitialCommit(_ context.Context, dir string) error {
	add := exec.Command("git", "add", "-A")
	add.Dir = dir
	if err := add.Run(); err != nil {
		return fmt.Errorf("git add: %w", err)
	}

	commit := exec.Command("git", "commit", "-m", "Initial commit (scaffolded by mold)")
	commit.Dir = dir
	if err := commit.Run(); err != nil {
		return fmt.Errorf("git commit: %w", err)
	}
	return nil
}

// StackFiles returns the list of template files for the given stack.
// It walks templates/stacks/<stack>/ and returns TemplateFile entries.
// Returns nil for "bare" or empty stack.
func StackFiles(stack string) []kit.TemplateFile {
	if stack == "" || stack == "bare" {
		return nil
	}

	prefix := "stacks/" + stack
	var files []kit.TemplateFile

	err := fs.WalkDir(templates.FS, prefix, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		// Skip .gitkeep files
		if d.Name() == ".gitkeep" {
			return nil
		}
		// Compute destination: strip the "stacks/<stack>/" prefix and ".tmpl" suffix
		rel := strings.TrimPrefix(path, prefix+"/")
		dst := strings.TrimSuffix(rel, ".tmpl")
		files = append(files, kit.TemplateFile{
			SrcPath:    path,
			DstPath:    dst,
			IsTemplate: strings.HasSuffix(path, ".tmpl"),
		})
		return nil
	})
	if err != nil {
		// If the directory doesn't exist, return nil (no stack files)
		return nil
	}

	return files
}

// allToolNames lists every non-claude tool that ToolFiles knows about.
// "claude" is always handled by kit files and is excluded here.
var allToolNames = []string{"codex", "cursor", "cline", "windsurf", "copilot", "aider", "gemini"}

// ToolFiles returns the list of template files for the given set of AI tools.
// It walks templates/tools/<tool>/ for each requested tool.
// "claude" is skipped (handled by kit files). "all" expands to every tool.
func ToolFiles(tools []string) []kit.TemplateFile {
	// Expand tool names, handling "all" and skipping "claude"
	expanded := make(map[string]bool)
	for _, t := range tools {
		if t == "all" {
			for _, name := range allToolNames {
				expanded[name] = true
			}
		} else if t != "claude" {
			expanded[t] = true
		}
	}

	if len(expanded) == 0 {
		return nil
	}

	var files []kit.TemplateFile
	for _, toolName := range allToolNames {
		if !expanded[toolName] {
			continue
		}
		prefix := "tools/" + toolName
		err := fs.WalkDir(templates.FS, prefix, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				return nil
			}
			if d.Name() == ".gitkeep" {
				return nil
			}
			rel := strings.TrimPrefix(path, prefix+"/")
			dst := strings.TrimSuffix(rel, ".tmpl")
			files = append(files, kit.TemplateFile{
				SrcPath:    path,
				DstPath:    dst,
				IsTemplate: strings.HasSuffix(path, ".tmpl"),
			})
			return nil
		})
		if err != nil {
			// If the directory doesn't exist, skip this tool
			continue
		}
	}

	return files
}

func printSummary(o *Options) {
	fmt.Println()
	fmt.Printf("Project '%s' created successfully!\n", o.ProjectName)
	fmt.Printf("  Directory: %s\n", o.ProjectDir)
	fmt.Printf("  Kit: %s\n", o.Kit.Name())
	fmt.Printf("  Stack: %s\n", o.TechStack)
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Printf("  cd %s\n", o.ProjectDir)
	switch o.Kit.Name() {
	case "beads":
		fmt.Println("  bd ready           # See available work")
	case "forge":
		if o.UseBeads {
			fmt.Println("  bd ready           # See available work")
		}
		fmt.Println("  /ideate            # Start brainstorming")
	default:
		fmt.Println("  cat docs/TODO.md   # See your task list")
	}
	fmt.Println("  claude             # Start coding with AI")
}
