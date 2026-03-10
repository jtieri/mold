package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

// ErrUnknownKey is returned when an unrecognized config key is used.
var ErrUnknownKey = errors.New("unknown config key")

// BaseDirOverride allows tests to redirect config file operations.
var BaseDirOverride string

// CustomKitEntry stores a registered custom kit's path.
type CustomKitEntry struct {
	Path string `toml:"path"`
}

// Config holds global mold configuration.
type Config struct {
	DefaultKit   string                    `toml:"default_kit"`
	DefaultStack string                    `toml:"default_stack"`
	Author       string                    `toml:"author"`
	GitInit      bool                      `toml:"git_init"`
	Tools        []string                  `toml:"tools"`
	CustomKits   map[string]CustomKitEntry `toml:"custom_kits"`
}

// ValidKeys returns the list of recognized config keys.
func ValidKeys() []string {
	return []string{"default_kit", "default_stack", "author", "git_init", "tools"}
}

// ConfigDir returns the configuration directory, creating it if needed.
func ConfigDir() (string, error) {
	var base string
	if BaseDirOverride != "" {
		base = BaseDirOverride
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("determining home directory: %w", err)
		}
		base = filepath.Join(home, ".config", "mold")
	}

	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", fmt.Errorf("creating config directory: %w", err)
	}
	return base, nil
}

// ConfigPath returns the path to config.toml.
func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.toml"), nil
}

// Load reads config from disk, returning defaults if the file doesn't exist.
func Load() (*Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}

	cfg := Default()
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}

	if _, err := toml.DecodeFile(path, cfg); err != nil {
		return nil, fmt.Errorf("reading config %s: %w", path, err)
	}
	if cfg.CustomKits == nil {
		cfg.CustomKits = map[string]CustomKitEntry{}
	}
	return cfg, nil
}

// Save writes config to disk as TOML.
func Save(cfg *Config) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}

	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating config file: %w", err)
	}
	defer f.Close()

	if err := toml.NewEncoder(f).Encode(cfg); err != nil {
		return fmt.Errorf("encoding config: %w", err)
	}
	return nil
}

// Get returns a config value as a string.
func (c *Config) Get(key string) (string, error) {
	switch key {
	case "default_kit":
		return c.DefaultKit, nil
	case "default_stack":
		return c.DefaultStack, nil
	case "author":
		return c.Author, nil
	case "git_init":
		return strconv.FormatBool(c.GitInit), nil
	case "tools":
		return strings.Join(c.Tools, ","), nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnknownKey, key)
	}
}

// Set updates a config value from a string.
func (c *Config) Set(key, value string) error {
	switch key {
	case "default_kit":
		c.DefaultKit = value
	case "default_stack":
		c.DefaultStack = value
	case "author":
		c.Author = value
	case "git_init":
		b, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("parsing git_init value: %w", err)
		}
		c.GitInit = b
	case "tools":
		c.Tools = strings.Split(value, ",")
		for i := range c.Tools {
			c.Tools[i] = strings.TrimSpace(c.Tools[i])
		}
	default:
		return fmt.Errorf("%w: %s", ErrUnknownKey, key)
	}
	return nil
}
