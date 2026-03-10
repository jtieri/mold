package config

// Default returns a Config with sensible defaults.
func Default() *Config {
	return &Config{
		DefaultKit:   "original",
		DefaultStack: "bare",
		Author:       "",
		GitInit:      true,
		Tools:        []string{"claude"},
		CustomKits:   map[string]CustomKitEntry{},
	}
}
