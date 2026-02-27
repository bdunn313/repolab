package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bdunn313/repolab/internal/config"
	"github.com/spf13/cobra"
)

var setCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Long: `Set a scalar configuration value.

Supported keys:
  labs_dir       Directory where labs are created
  templates_dir  Directory for custom templates (empty = built-in only)

Example:
  repolab config set labs_dir ~/Projects/Labs
  repolab config set templates_dir ~/.config/repolab/templates`,
	Args: cobra.ExactArgs(2),
	RunE: runSet,
}

func runSet(cmd *cobra.Command, args []string) error {
	key := args[0]
	value := args[1]

	// Expand ~ in value for path keys
	if len(value) > 1 && value[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("expanding home dir: %w", err)
		}
		value = filepath.Join(home, value[2:])
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	switch key {
	case "labs_dir":
		cfg.LabsDir = value
	case "templates_dir":
		cfg.TemplatesDir = value
	default:
		return fmt.Errorf("unknown config key %q; supported keys: labs_dir, templates_dir", key)
	}

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Printf("Set %s = %s\n", key, value)
	return nil
}
