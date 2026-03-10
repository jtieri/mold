package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/BurntSushi/toml"
)

// MetadataFile is the name of the project metadata file written by mold.
const MetadataFile = ".mold.toml"

// Metadata records how a project was scaffolded so that upgrade can
// reconstruct the same file set from updated templates.
type Metadata struct {
	Kit       string   `toml:"kit"`
	Stack     string   `toml:"stack"`
	Tools     []string `toml:"tools"`
	Version   string   `toml:"version"`
	CreatedAt string   `toml:"created_at"`
}

// WriteMetadata writes a .mold.toml file into projectDir.
func WriteMetadata(projectDir string, m *Metadata) error {
	path := filepath.Join(projectDir, MetadataFile)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("creating directory for %s: %w", MetadataFile, err)
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating %s: %w", MetadataFile, err)
	}
	defer f.Close()

	if err := toml.NewEncoder(f).Encode(m); err != nil {
		return fmt.Errorf("encoding %s: %w", MetadataFile, err)
	}
	return nil
}

// ReadMetadata reads and parses a .mold.toml file from projectDir.
func ReadMetadata(projectDir string) (*Metadata, error) {
	path := filepath.Join(projectDir, MetadataFile)
	var m Metadata
	if _, err := toml.DecodeFile(path, &m); err != nil {
		return nil, fmt.Errorf("reading %s: %w", MetadataFile, err)
	}
	return &m, nil
}

// NewMetadata creates a Metadata value from scaffold options and the current
// mold version string.
func NewMetadata(kitName, stack, version string, tools []string) *Metadata {
	return &Metadata{
		Kit:       kitName,
		Stack:     stack,
		Tools:     tools,
		Version:   version,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}
