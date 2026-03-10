package cli

import (
	"testing"

	"github.com/jtieri/mold/internal/config"
)

// --- configCmd structure tests ---

func TestConfigCommandStructure(t *testing.T) {
	if configCmd.Use != "config" {
		t.Errorf("configCmd.Use = %q, want %q", configCmd.Use, "config")
	}
	if configCmd.Short == "" {
		t.Error("configCmd.Short is empty")
	}
}

func TestConfigSubcommands(t *testing.T) {
	names := make(map[string]bool)
	for _, c := range configCmd.Commands() {
		names[c.Name()] = true
	}

	want := []string{"set", "get", "list", "reset"}
	for _, name := range want {
		if !names[name] {
			t.Errorf("configCmd missing subcommand %q", name)
		}
	}
}

// --- config set / get round-trip ---

func TestConfigSetAndGet(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	t.Cleanup(func() { config.BaseDirOverride = "" })
	resetNewFlags()

	// Set author.
	rootCmd.SetArgs([]string{"config", "set", "author", "Jane Doe"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("config set error = %v", err)
	}

	// Get author.
	rootCmd.SetArgs([]string{"config", "get", "author"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("config get error = %v", err)
	}

	// Verify through the config package directly.
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load() error = %v", err)
	}
	if cfg.Author != "Jane Doe" {
		t.Errorf("Author = %q, want %q", cfg.Author, "Jane Doe")
	}
}

func TestConfigSetAllKeys(t *testing.T) {
	tests := []struct {
		key   string
		value string
	}{
		{"default_kit", "beads"},
		{"default_stack", "go"},
		{"author", "Test User"},
		{"git_init", "false"},
		{"tools", "claude,cursor"},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			config.BaseDirOverride = t.TempDir()
			t.Cleanup(func() { config.BaseDirOverride = "" })
			resetNewFlags()

			rootCmd.SetArgs([]string{"config", "set", tt.key, tt.value})
			if err := rootCmd.Execute(); err != nil {
				t.Fatalf("config set %s %s error = %v", tt.key, tt.value, err)
			}

			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("config.Load() error = %v", err)
			}
			got, err := cfg.Get(tt.key)
			if err != nil {
				t.Fatalf("cfg.Get(%q) error = %v", tt.key, err)
			}
			if got != tt.value {
				t.Errorf("cfg.Get(%q) = %q, want %q", tt.key, got, tt.value)
			}
		})
	}
}

// --- config set invalid key ---

func TestConfigSetInvalidKey(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	t.Cleanup(func() { config.BaseDirOverride = "" })
	resetNewFlags()

	rootCmd.SetArgs([]string{"config", "set", "nonexistent_key", "value"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for invalid config key, got nil")
	}
}

// --- config get invalid key ---

func TestConfigGetInvalidKey(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	t.Cleanup(func() { config.BaseDirOverride = "" })
	resetNewFlags()

	rootCmd.SetArgs([]string{"config", "get", "nonexistent_key"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for invalid config key, got nil")
	}
}

// --- config set missing args ---

func TestConfigSetMissingArgs(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	t.Cleanup(func() { config.BaseDirOverride = "" })
	resetNewFlags()

	rootCmd.SetArgs([]string{"config", "set", "author"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing value argument, got nil")
	}
}

func TestConfigGetMissingArgs(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	t.Cleanup(func() { config.BaseDirOverride = "" })
	resetNewFlags()

	rootCmd.SetArgs([]string{"config", "get"})
	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected error for missing key argument, got nil")
	}
}

// --- config list ---

func TestConfigList(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	t.Cleanup(func() { config.BaseDirOverride = "" })
	resetNewFlags()

	rootCmd.SetArgs([]string{"config", "list"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("config list error = %v", err)
	}
}

func TestConfigListAfterSet(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	t.Cleanup(func() { config.BaseDirOverride = "" })
	resetNewFlags()

	// Set a value first.
	rootCmd.SetArgs([]string{"config", "set", "author", "List Tester"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("config set error = %v", err)
	}

	// List should succeed.
	rootCmd.SetArgs([]string{"config", "list"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("config list error = %v", err)
	}
}

// --- config reset ---

func TestConfigReset(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	t.Cleanup(func() { config.BaseDirOverride = "" })
	resetNewFlags()

	// Set a non-default value.
	rootCmd.SetArgs([]string{"config", "set", "author", "Custom Author"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("config set error = %v", err)
	}

	// Reset.
	rootCmd.SetArgs([]string{"config", "reset"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("config reset error = %v", err)
	}

	// Verify defaults restored.
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load() error = %v", err)
	}
	if cfg.Author != "" {
		t.Errorf("After reset, Author = %q, want empty", cfg.Author)
	}
	if cfg.DefaultKit != "original" {
		t.Errorf("After reset, DefaultKit = %q, want %q", cfg.DefaultKit, "original")
	}
	if cfg.DefaultStack != "bare" {
		t.Errorf("After reset, DefaultStack = %q, want %q", cfg.DefaultStack, "bare")
	}
	if !cfg.GitInit {
		t.Error("After reset, GitInit = false, want true")
	}
}

func TestConfigResetIdempotent(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	t.Cleanup(func() { config.BaseDirOverride = "" })
	resetNewFlags()

	// Reset twice should not error.
	rootCmd.SetArgs([]string{"config", "reset"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("first config reset error = %v", err)
	}
	rootCmd.SetArgs([]string{"config", "reset"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("second config reset error = %v", err)
	}
}
