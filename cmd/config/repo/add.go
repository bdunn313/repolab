package repo

import (
	"fmt"
	"os"
	"path/filepath"

	igit "github.com/bdunn313/repolab/internal/git"
	"github.com/bdunn313/repolab/internal/config"
	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <path>",
	Short: "Register a repo",
	Long:  "Add a repo path to the global registry so it can be used in labs.",
	Args:  cobra.ExactArgs(1),
	RunE:  runAdd,
}

func runAdd(cmd *cobra.Command, args []string) error {
	path := args[0]

	// Expand ~ in path
	if len(path) > 1 && path[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("expanding home dir: %w", err)
		}
		path = filepath.Join(home, path[2:])
	}

	// Make absolute
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolving path: %w", err)
	}

	// Check if path exists
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return fmt.Errorf("path does not exist: %s", absPath)
	}

	// Check if it is a git repository
	if !igit.IsRepo(absPath) {
		fmt.Printf("  Warning: %s does not appear to be a git repository\n", absPath)
		var confirmed bool
		if err := huh.NewForm(huh.NewGroup(
			huh.NewConfirm().Title("Add it anyway?").Value(&confirmed),
		)).Run(); err != nil {
			return err
		}
		if !confirmed {
			return nil
		}
	}

	// Check if already registered
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	for _, r := range cfg.Repos {
		if r.Path == absPath {
			return fmt.Errorf("repo already registered: %s", absPath)
		}
	}

	if err := config.AddRepo(absPath); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Printf("Registered: %s\n", absPath)
	return nil
}
