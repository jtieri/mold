package cli

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"

	"github.com/jtieri/mold/internal/config"
	"github.com/jtieri/mold/internal/kit"
)

func init() {
	rootCmd.AddCommand(kitCmd)
	kitCmd.AddCommand(kitListCmd, kitInfoCmd, kitAddCmd, kitRemoveCmd)
}

var kitCmd = &cobra.Command{
	Use:   "kit",
	Short: "Manage project scaffolding kits",
	Long:  `List available kits, view details, or register and remove custom kits.`,
}

// registerCustomKits loads all custom kits from config into the kit registry.
func registerCustomKits(cfg *config.Config) {
	for _, entry := range cfg.CustomKits {
		ck, err := kit.LoadCustomKit(entry.Path)
		if err != nil {
			// Skip kits that can't be loaded (e.g. deleted directory).
			continue
		}
		kit.Register(ck)
	}
}

var kitListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available kits",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}

		registerCustomKits(cfg)

		names := kit.List()
		sort.Strings(names)

		// Find the longest name for alignment.
		maxLen := 0
		for _, name := range names {
			if len(name) > maxLen {
				maxLen = len(name)
			}
		}

		fmt.Fprintln(cmd.OutOrStdout(), "Available kits:")
		for _, name := range names {
			k, err := kit.Get(name)
			if err != nil {
				continue
			}
			suffix := ""
			if name == cfg.DefaultKit {
				suffix = " (default)"
			}
			if _, ok := cfg.CustomKits[name]; ok {
				suffix += " (custom)"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "  %-*s  %s%s\n", maxLen, name, k.Description(), suffix)
		}
		return nil
	},
}

var kitAddCmd = &cobra.Command{
	Use:   "add <path>",
	Short: "Register a custom kit from a local directory",
	Long: `Register a custom kit from a local directory containing template files
and a kit.toml metadata file.

The kit.toml file must contain at minimum:
  name = "my-kit"
  description = "Description of my kit"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := args[0]

		// Load and validate the kit.
		ck, err := kit.LoadCustomKit(dir)
		if err != nil {
			return fmt.Errorf("invalid kit: %w", err)
		}

		// Check for name conflicts with built-in kits.
		if _, err := kit.Get(ck.Name()); err == nil {
			return fmt.Errorf("a kit named %q already exists", ck.Name())
		}

		// Load config and check for duplicate custom kit names.
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}
		if _, exists := cfg.CustomKits[ck.Name()]; exists {
			return fmt.Errorf("custom kit %q is already registered", ck.Name())
		}

		// Persist the custom kit entry.
		cfg.CustomKits[ck.Name()] = config.CustomKitEntry{Path: ck.Dir()}
		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("saving config: %w", err)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Registered custom kit %q from %s\n", ck.Name(), ck.Dir())
		return nil
	},
}

var kitRemoveCmd = &cobra.Command{
	Use:   "remove <name>",
	Short: "Unregister a custom kit",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("loading config: %w", err)
		}

		if _, exists := cfg.CustomKits[name]; !exists {
			return fmt.Errorf("no custom kit named %q is registered", name)
		}

		delete(cfg.CustomKits, name)
		kit.Unregister(name)

		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("saving config: %w", err)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Removed custom kit %q\n", name)
		return nil
	},
}

var kitInfoCmd = &cobra.Command{
	Use:   "info <name>",
	Short: "Show detailed information about a kit",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]

		// Load custom kits so they are available for info lookup.
		if cfg, err := config.Load(); err == nil {
			registerCustomKits(cfg)
		}

		k, err := kit.Get(name)
		if err != nil {
			return fmt.Errorf("unknown kit %q — run 'mold kit list' to see available kits", name)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Kit: %s\n", k.Name())
		fmt.Fprintf(cmd.OutOrStdout(), "Description: %s\n", k.Description())
		fmt.Fprintln(cmd.OutOrStdout())
		fmt.Fprintln(cmd.OutOrStdout(), "Files:")
		for _, f := range k.Files() {
			fmt.Fprintf(cmd.OutOrStdout(), "  %s\n", f.DstPath)
		}
		return nil
	},
}
