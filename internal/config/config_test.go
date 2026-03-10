package config

import (
	"errors"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()
	if cfg.DefaultKit != "original" {
		t.Errorf("DefaultKit = %q, want %q", cfg.DefaultKit, "original")
	}
	if cfg.DefaultStack != "bare" {
		t.Errorf("DefaultStack = %q, want %q", cfg.DefaultStack, "bare")
	}
	if cfg.Author != "" {
		t.Errorf("Author = %q, want empty", cfg.Author)
	}
	if !cfg.GitInit {
		t.Error("GitInit = false, want true")
	}
	if len(cfg.Tools) != 1 || cfg.Tools[0] != "claude" {
		t.Errorf("Tools = %v, want [claude]", cfg.Tools)
	}
}

func TestLoadNonExistent(t *testing.T) {
	BaseDirOverride = t.TempDir()
	defer func() { BaseDirOverride = "" }()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DefaultKit != "original" {
		t.Errorf("expected defaults, got DefaultKit = %q", cfg.DefaultKit)
	}
}

func TestSaveAndLoad(t *testing.T) {
	BaseDirOverride = t.TempDir()
	defer func() { BaseDirOverride = "" }()

	original := &Config{
		DefaultKit:   "beads",
		DefaultStack: "go",
		Author:       "test-author",
		GitInit:      false,
		Tools:        []string{"claude", "cursor", "aider"},
	}

	if err := Save(original); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if loaded.DefaultKit != original.DefaultKit {
		t.Errorf("DefaultKit = %q, want %q", loaded.DefaultKit, original.DefaultKit)
	}
	if loaded.DefaultStack != original.DefaultStack {
		t.Errorf("DefaultStack = %q, want %q", loaded.DefaultStack, original.DefaultStack)
	}
	if loaded.Author != original.Author {
		t.Errorf("Author = %q, want %q", loaded.Author, original.Author)
	}
	if loaded.GitInit != original.GitInit {
		t.Errorf("GitInit = %v, want %v", loaded.GitInit, original.GitInit)
	}
	if len(loaded.Tools) != len(original.Tools) {
		t.Fatalf("Tools len = %d, want %d", len(loaded.Tools), len(original.Tools))
	}
	for i, tool := range loaded.Tools {
		if tool != original.Tools[i] {
			t.Errorf("Tools[%d] = %q, want %q", i, tool, original.Tools[i])
		}
	}
}

func TestGetSet(t *testing.T) {
	cfg := Default()

	tests := []struct {
		key   string
		value string
		get   string
	}{
		{"default_kit", "beads", "beads"},
		{"default_stack", "go", "go"},
		{"author", "John Doe", "John Doe"},
		{"git_init", "false", "false"},
		{"tools", "claude,cursor", "claude,cursor"},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			if err := cfg.Set(tt.key, tt.value); err != nil {
				t.Fatalf("Set(%q, %q) error = %v", tt.key, tt.value, err)
			}
			got, err := cfg.Get(tt.key)
			if err != nil {
				t.Fatalf("Get(%q) error = %v", tt.key, err)
			}
			if got != tt.get {
				t.Errorf("Get(%q) = %q, want %q", tt.key, got, tt.get)
			}
		})
	}
}

func TestSetInvalidKey(t *testing.T) {
	cfg := Default()
	err := cfg.Set("nonexistent", "value")
	if !errors.Is(err, ErrUnknownKey) {
		t.Errorf("Set() error = %v, want ErrUnknownKey", err)
	}
}

func TestGetInvalidKey(t *testing.T) {
	cfg := Default()
	_, err := cfg.Get("nonexistent")
	if !errors.Is(err, ErrUnknownKey) {
		t.Errorf("Get() error = %v, want ErrUnknownKey", err)
	}
}

func TestSetToolsFromString(t *testing.T) {
	cfg := Default()
	if err := cfg.Set("tools", "claude, cursor, aider"); err != nil {
		t.Fatalf("Set() error = %v", err)
	}
	want := []string{"claude", "cursor", "aider"}
	if len(cfg.Tools) != len(want) {
		t.Fatalf("Tools len = %d, want %d", len(cfg.Tools), len(want))
	}
	for i, tool := range cfg.Tools {
		if tool != want[i] {
			t.Errorf("Tools[%d] = %q, want %q", i, tool, want[i])
		}
	}
}

func TestValidKeys(t *testing.T) {
	keys := ValidKeys()
	expected := map[string]bool{
		"default_kit":   true,
		"default_stack": true,
		"author":        true,
		"git_init":      true,
		"tools":         true,
	}
	if len(keys) != len(expected) {
		t.Fatalf("ValidKeys() len = %d, want %d", len(keys), len(expected))
	}
	for _, k := range keys {
		if !expected[k] {
			t.Errorf("unexpected key %q in ValidKeys()", k)
		}
	}
}
