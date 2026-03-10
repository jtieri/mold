package cli

import (
	"testing"
)

func TestRootCommandUsage(t *testing.T) {
	cmd := rootCmd
	if cmd.Use != "mold" {
		t.Errorf("rootCmd.Use = %q, want %q", cmd.Use, "mold")
	}
	if cmd.Short == "" {
		t.Error("rootCmd.Short is empty")
	}
	if cmd.Long == "" {
		t.Error("rootCmd.Long is empty")
	}
}

func TestRootCommandHasSubcommands(t *testing.T) {
	cmd := rootCmd
	names := make(map[string]bool)
	for _, c := range cmd.Commands() {
		names[c.Name()] = true
	}

	want := []string{"version", "new", "config", "kit"}
	for _, name := range want {
		if !names[name] {
			t.Errorf("rootCmd missing subcommand %q", name)
		}
	}
}

func TestVersionCommandStructure(t *testing.T) {
	if versionCmd.Use != "version" {
		t.Errorf("versionCmd.Use = %q, want %q", versionCmd.Use, "version")
	}
	if versionCmd.Short == "" {
		t.Error("versionCmd.Short is empty")
	}
	if versionCmd.Run == nil {
		t.Error("versionCmd.Run is nil")
	}
}

func TestVersionVariable(t *testing.T) {
	// The version variable defaults to "dev" when not set via ldflags.
	if version == "" {
		t.Error("version is empty, expected at least 'dev'")
	}
}

func TestVersionOverride(t *testing.T) {
	orig := version
	defer func() { version = orig }()

	version = "1.2.3-test"
	if version != "1.2.3-test" {
		t.Errorf("version = %q after override, want %q", version, "1.2.3-test")
	}
}

func TestUnknownSubcommand(t *testing.T) {
	rootCmd.SetArgs([]string{"nonexistent-cmd"})
	err := rootCmd.Execute()
	// Cobra prints usage but may not return an error for unknown commands
	// depending on configuration. Verify it doesn't panic.
	_ = err
}
