package scaffold

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/jtieri/mold/internal/kit"
	"github.com/jtieri/mold/templates"
)

// FileAction describes what an upgrade would do for a single file.
type FileAction int

const (
	// ActionUnchanged means the file matches the latest template.
	ActionUnchanged FileAction = iota
	// ActionUpdate means the file will be updated to match the latest template.
	ActionUpdate
	// ActionCreate means the file is new and will be created.
	ActionCreate
	// ActionSkip means the file was modified by the user and will be skipped.
	ActionSkip
)

// String returns a human-readable label for the action.
func (a FileAction) String() string {
	switch a {
	case ActionUnchanged:
		return "unchanged"
	case ActionUpdate:
		return "update"
	case ActionCreate:
		return "create"
	case ActionSkip:
		return "skip (user-modified)"
	default:
		return "unknown"
	}
}

// FilePlan describes the planned action for a single file during upgrade.
type FilePlan struct {
	DstPath string
	Action  FileAction
}

// UpgradeOptions configures the upgrade process.
type UpgradeOptions struct {
	ProjectDir string
	Kit        kit.Kit
	Meta       *Metadata
	Data       *TemplateData
	DryRun     bool
	Force      bool
	Version    string
}

// PlanUpgrade computes the list of file actions without writing anything.
// It compares each template-rendered file against the file on disk to
// determine whether the file is new, unchanged, updated, or user-modified.
func PlanUpgrade(o *UpgradeOptions) ([]FilePlan, error) {
	allFiles := collectFiles(o.Kit, o.Meta)

	var plans []FilePlan
	for _, tf := range allFiles {
		rendered, err := renderFile(tf, o.Kit, o.Data)
		if err != nil {
			return nil, fmt.Errorf("rendering %s: %w", tf.DstPath, err)
		}

		dst := filepath.Join(o.ProjectDir, tf.DstPath)
		existing, readErr := os.ReadFile(dst)

		switch {
		case os.IsNotExist(readErr):
			plans = append(plans, FilePlan{DstPath: tf.DstPath, Action: ActionCreate})

		case readErr != nil:
			return nil, fmt.Errorf("reading %s: %w", tf.DstPath, readErr)

		case bytes.Equal(existing, rendered):
			plans = append(plans, FilePlan{DstPath: tf.DstPath, Action: ActionUnchanged})

		default:
			// File exists and differs from the latest template.
			// Check if the user modified it by comparing against the
			// old rendered content. Since we don't store old rendered
			// hashes, we treat any difference as potentially user-modified
			// unless --force is used.
			if o.Force {
				plans = append(plans, FilePlan{DstPath: tf.DstPath, Action: ActionUpdate})
			} else {
				plans = append(plans, FilePlan{DstPath: tf.DstPath, Action: ActionSkip})
			}
		}
	}

	return plans, nil
}

// ApplyUpgrade executes the upgrade plan, writing files to disk.
func ApplyUpgrade(o *UpgradeOptions, plans []FilePlan) error {
	allFiles := collectFiles(o.Kit, o.Meta)
	fileMap := make(map[string]kit.TemplateFile, len(allFiles))
	for _, tf := range allFiles {
		fileMap[tf.DstPath] = tf
	}

	for _, p := range plans {
		if p.Action == ActionUnchanged || p.Action == ActionSkip {
			continue
		}

		tf, ok := fileMap[p.DstPath]
		if !ok {
			return fmt.Errorf("internal error: no template for %s", p.DstPath)
		}

		rendered, err := renderFile(tf, o.Kit, o.Data)
		if err != nil {
			return fmt.Errorf("rendering %s: %w", p.DstPath, err)
		}

		dst := filepath.Join(o.ProjectDir, p.DstPath)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return fmt.Errorf("creating directory for %s: %w", p.DstPath, err)
		}
		if err := os.WriteFile(dst, rendered, 0o644); err != nil {
			return fmt.Errorf("writing %s: %w", p.DstPath, err)
		}
	}

	// Update metadata version.
	o.Meta.Version = o.Version
	if err := WriteMetadata(o.ProjectDir, o.Meta); err != nil {
		return fmt.Errorf("updating metadata: %w", err)
	}

	return nil
}

// collectFiles returns all template files (kit + stack + tools) for the
// project based on its metadata.
func collectFiles(k kit.Kit, meta *Metadata) []kit.TemplateFile {
	files := k.Files()
	files = append(files, StackFiles(meta.Stack)...)
	files = append(files, ToolFiles(meta.Tools)...)
	return files
}

// renderFile renders a single TemplateFile using the appropriate filesystem.
func renderFile(tf kit.TemplateFile, k kit.Kit, data *TemplateData) ([]byte, error) {
	// Determine which filesystem to use. Kit files use the kit's FS,
	// while stack and tool files use the global templates.FS.
	fsys := templateFS(tf, k)

	if tf.IsTemplate {
		return RenderTemplate(fsys, tf.SrcPath, data)
	}
	content, err := fs.ReadFile(fsys, tf.SrcPath)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", tf.SrcPath, err)
	}
	return content, nil
}

// templateFS returns the appropriate fs.FS for a template file.
// Kit files use the kit's FS; stack/tool files use the embedded templates.FS.
func templateFS(tf kit.TemplateFile, k kit.Kit) fs.FS {
	if strings.HasPrefix(tf.SrcPath, "stacks/") || strings.HasPrefix(tf.SrcPath, "tools/") {
		return templates.FS
	}
	return k.FS()
}

