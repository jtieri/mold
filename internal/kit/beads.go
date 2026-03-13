package kit

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"

	"github.com/jtieri/mold/templates"
)

// Installer handles external tool installation for a kit.
type Installer interface {
	// Install attempts to install or initialize external tools in projectDir.
	Install(ctx context.Context, projectDir string) error
}

// InstallerFunc adapts a plain function to the Installer interface.
type InstallerFunc func(ctx context.Context, projectDir string) error

func (f InstallerFunc) Install(ctx context.Context, projectDir string) error {
	return f(ctx, projectDir)
}

// NoopInstaller is an Installer that does nothing. Useful for tests.
var NoopInstaller Installer = InstallerFunc(func(_ context.Context, _ string) error { return nil })

// BeadsKit scaffolds a project using the Beads workflow with git-backed
// issue tracking via the bd CLI.
type BeadsKit struct {
	// BdInstaller handles bd CLI detection and installation.
	// If nil, the default installer that checks PATH and runs go install is used.
	BdInstaller Installer
}

func init() {
	Register(&BeadsKit{})
}

// Name returns "beads".
func (k *BeadsKit) Name() string { return "beads" }

// Description returns a human-readable description.
func (k *BeadsKit) Description() string {
	return "Beads workflow with git-backed issue tracking via bd CLI"
}

// Files returns the template files for the beads kit.
func (k *BeadsKit) Files() []TemplateFile {
	return []TemplateFile{
		{SrcPath: "beads/CLAUDE.md.tmpl", DstPath: "CLAUDE.md", IsTemplate: true},
		{SrcPath: "beads/BEADS.md.tmpl", DstPath: "BEADS.md", IsTemplate: false},
		{SrcPath: "beads/ARCHITECTURE.md.tmpl", DstPath: "ARCHITECTURE.md", IsTemplate: true},
		{SrcPath: "beads/settings.json.tmpl", DstPath: ".claude/settings.json", IsTemplate: true},
		{SrcPath: "beads/commands/feature.md.tmpl", DstPath: ".claude/commands/feature.md", IsTemplate: false},
		{SrcPath: "beads/commands/review.md.tmpl", DstPath: ".claude/commands/review.md", IsTemplate: false},
		{SrcPath: "beads/commands/fix.md.tmpl", DstPath: ".claude/commands/fix.md", IsTemplate: false},
		{SrcPath: "beads/commands/session-start.md.tmpl", DstPath: ".claude/commands/session-start.md", IsTemplate: false},
		{SrcPath: "beads/commands/session-end.md.tmpl", DstPath: ".claude/commands/session-end.md", IsTemplate: false},
		{SrcPath: "beads/.repomixignore.tmpl", DstPath: ".repomixignore", IsTemplate: true},
		{SrcPath: "beads/repomix.config.json.tmpl", DstPath: "repomix.config.json", IsTemplate: false},
		{SrcPath: "beads/.github/workflows/ai-review.yml.tmpl", DstPath: ".github/workflows/ai-review.yml", IsTemplate: true},
	}
}

// FS returns the embedded template filesystem.
func (k *BeadsKit) FS() fs.FS { return templates.FS }

// PostInstall delegates to BdInstaller (or the default installer) to check
// for the bd CLI and attempt to install it if missing.
func (k *BeadsKit) PostInstall(ctx context.Context, projectDir string) error {
	inst := k.BdInstaller
	if inst == nil {
		inst = InstallerFunc(defaultBdInstall)
	}
	return inst.Install(ctx, projectDir)
}

// defaultBdInstall checks for the bd CLI and attempts the official install script if missing.
func defaultBdInstall(_ context.Context, projectDir string) error {
	if _, err := exec.LookPath("bd"); err == nil {
		// bd is available, try to initialize beads in the project
		cmd := exec.Command("bd", "init", "--quiet")
		cmd.Dir = projectDir
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if initErr := cmd.Run(); initErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: bd init failed: %v\n", initErr)
		}
		return nil
	}

	// bd not found — try the official install script
	fmt.Println("Beads (bd) not found. Attempting install via official script...")
	cmd := exec.Command("bash", "-c", "curl -fsSL https://raw.githubusercontent.com/steveyegge/beads/main/scripts/install.sh | bash")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Could not install Beads automatically.")
		fmt.Fprintln(os.Stderr, "Install manually using one of these methods:")
		fmt.Fprintln(os.Stderr, "  brew install beads")
		fmt.Fprintln(os.Stderr, "  go install github.com/steveyegge/beads/cmd/bd@latest")
		fmt.Fprintln(os.Stderr, "  curl -fsSL https://raw.githubusercontent.com/steveyegge/beads/main/scripts/install.sh | bash")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "More info: https://github.com/steveyegge/beads")
		fmt.Fprintln(os.Stderr, "")
		// Not a fatal error — the project is still usable without bd
		return nil
	}

	fmt.Println("Beads (bd) installed successfully.")

	// Now initialize beads in the project
	initCmd := exec.Command("bd", "init", "--quiet")
	initCmd.Dir = projectDir
	initCmd.Stdout = os.Stdout
	initCmd.Stderr = os.Stderr
	if initErr := initCmd.Run(); initErr != nil {
		fmt.Fprintf(os.Stderr, "Warning: bd init failed: %v\n", initErr)
	}

	return nil
}
