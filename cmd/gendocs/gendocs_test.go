package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jtieri/mold/internal/cli"
	"github.com/spf13/cobra/doc"
)

func TestGenManPages(t *testing.T) {
	dir := t.TempDir()

	header := &doc.GenManHeader{
		Title:   "MOLD",
		Section: "1",
		Source:  "mold",
		Manual:  "Mold Manual",
	}

	cmd := cli.RootCmd()
	cmd.DisableAutoGenTag = true

	if err := doc.GenManTree(cmd, header, dir); err != nil {
		t.Fatalf("GenManTree failed: %v", err)
	}

	// Verify man pages were generated for expected commands.
	expected := []string{
		"mold.1",
		"mold-new.1",
		"mold-init.1",
		"mold-config.1",
		"mold-kit.1",
		"mold-doctor.1",
		"mold-upgrade.1",
		"mold-completion.1",
		"mold-version.1",
	}

	for _, name := range expected {
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		if err != nil {
			t.Errorf("expected man page %s not found: %v", name, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("man page %s is empty", name)
		}
	}
}
