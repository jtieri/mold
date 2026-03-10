package kit

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// KitMeta holds metadata parsed from a kit.toml file.
type KitMeta struct {
	Name        string `toml:"name"`
	Description string `toml:"description"`
}

// CustomKit implements Kit for a user-provided template directory.
type CustomKit struct {
	meta KitMeta
	dir  string // absolute path to the kit directory
}

// LoadCustomKit loads and validates a custom kit from the given directory.
func LoadCustomKit(dir string) (*CustomKit, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolving kit path: %w", err)
	}

	// Validate the directory exists.
	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("kit directory %q: %w", abs, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("kit path %q is not a directory", abs)
	}

	// Parse kit.toml metadata.
	metaPath := filepath.Join(abs, "kit.toml")
	var meta KitMeta
	if _, err := toml.DecodeFile(metaPath, &meta); err != nil {
		return nil, fmt.Errorf("reading kit.toml in %q: %w", abs, err)
	}
	if meta.Name == "" {
		return nil, fmt.Errorf("kit.toml in %q: name is required", abs)
	}

	// Validate the kit has at least one template file.
	files, err := discoverFiles(abs)
	if err != nil {
		return nil, fmt.Errorf("discovering files in %q: %w", abs, err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("kit %q has no template files", abs)
	}

	return &CustomKit{meta: meta, dir: abs}, nil
}

// Name returns the kit's name from kit.toml.
func (k *CustomKit) Name() string { return k.meta.Name }

// Description returns the kit's description from kit.toml.
func (k *CustomKit) Description() string { return k.meta.Description }

// Files returns the template files discovered in the kit directory.
func (k *CustomKit) Files() []TemplateFile {
	files, _ := discoverFiles(k.dir)
	return files
}

// FS returns the kit directory as an fs.FS.
func (k *CustomKit) FS() fs.FS { return os.DirFS(k.dir) }

// PostInstall is a no-op for custom kits.
func (k *CustomKit) PostInstall(_ context.Context, _ string) error { return nil }

// Dir returns the absolute path to the kit directory.
func (k *CustomKit) Dir() string { return k.dir }

// discoverFiles walks the kit directory and returns TemplateFile entries.
// It skips kit.toml and hidden files/directories.
func discoverFiles(dir string) ([]TemplateFile, error) {
	var files []TemplateFile
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		name := d.Name()

		// Skip VCS directories (but not the root). Other hidden directories
		// like .claude/ and .github/ are allowed so custom kits can provide
		// slash commands and CI workflows.
		if d.IsDir() && path != dir && (name == ".git" || name == ".hg" || name == ".svn") {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}

		// Skip kit.toml metadata file.
		if name == "kit.toml" {
			return nil
		}

		// Compute relative path within kit directory.
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		// Destination strips .tmpl suffix.
		dst := strings.TrimSuffix(rel, ".tmpl")

		files = append(files, TemplateFile{
			SrcPath:    rel,
			DstPath:    dst,
			IsTemplate: strings.HasSuffix(rel, ".tmpl"),
		})
		return nil
	})
	return files, err
}
