package kit

import (
	"context"
	"fmt"
	"io/fs"
)

// TemplateFile maps a template source to its output destination.
type TemplateFile struct {
	// SrcPath is the path within the embedded template filesystem.
	SrcPath string
	// DstPath is the relative output path within the project directory.
	DstPath string
	// IsTemplate indicates whether the file should be rendered with text/template.
	IsTemplate bool
}

// Kit defines the interface for a project scaffolding kit.
type Kit interface {
	// Name returns the short identifier for this kit.
	Name() string
	// Description returns a human-readable description.
	Description() string
	// Files returns the list of template files to render.
	Files() []TemplateFile
	// FS returns the embedded filesystem containing templates.
	FS() fs.FS
	// PostInstall runs any post-scaffolding setup.
	PostInstall(ctx context.Context, projectDir string) error
}

// registry holds all registered kits by name.
var registry = map[string]Kit{}

// Register adds a kit to the registry.
func Register(k Kit) {
	registry[k.Name()] = k
}

// Get returns a kit by name or an error if not found.
func Get(name string) (Kit, error) {
	k, ok := registry[name]
	if !ok {
		return nil, fmt.Errorf("unknown kit: %q", name)
	}
	return k, nil
}

// Unregister removes a kit from the registry.
func Unregister(name string) {
	delete(registry, name)
}

// List returns all registered kit names.
func List() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	return names
}
