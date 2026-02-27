package repo

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bdunn313/repolab/internal/config"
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

	// Check if it looks like a git repo
	gitDir := filepath.Join(absPath, ".git")
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		fmt.Printf("Warning: %s does not appear to be a git repository (no .git found)\n", absPath)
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
