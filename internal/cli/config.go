package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jtieri/mold/internal/config"
)

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configSetCmd, configGetCmd, configListCmd, configResetCmd)
}

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage mold configuration",
	Long:  `View and modify mold's global configuration stored at ~/.config/mold/config.toml.`,
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if err := cfg.Set(args[0], args[1]); err != nil {
			return err
		}
		if err := config.Save(cfg); err != nil {
			return err
		}
		fmt.Printf("Set %s = %s\n", args[0], args[1])
		return nil
	},
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Get a configuration value",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		val, err := cfg.Get(args[0])
		if err != nil {
			return err
		}
		fmt.Println(val)
		return nil
	},
}

var configListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all configuration values",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		for _, key := range config.ValidKeys() {
			val, _ := cfg.Get(key)
			fmt.Printf("%-15s = %s\n", key, val)
		}
		return nil
	},
}

var configResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Reset configuration to defaults",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Default()
		if err := config.Save(cfg); err != nil {
			return err
		}
		fmt.Println("Configuration reset to defaults.")
		for _, key := range config.ValidKeys() {
			val, _ := cfg.Get(key)
			fmt.Printf("  %-15s = %s\n", key, val)
		}
		return nil
	},
}

// init registers valid key completions
func init() {
	keys := config.ValidKeys()
	keyList := strings.Join(keys, ", ")
	configSetCmd.Long = fmt.Sprintf("Set a configuration value.\n\nValid keys: %s", keyList)
	configGetCmd.Long = fmt.Sprintf("Get a configuration value.\n\nValid keys: %s", keyList)
}
