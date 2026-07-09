package repodir

import (
	"fmt"
	"os"

	"github.com/bdunn313/repolab/internal/config"
	"github.com/bdunn313/repolab/internal/pathutil"
	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <path>",
	Short: "Register a watched repo directory",
	Long:  "Add a directory to the watch list; its immediate git-repo children are discovered live on every config load.",
	Args:  cobra.ExactArgs(1),
	RunE:  runAdd,
}

func runAdd(cmd *cobra.Command, args []string) error {
	absPath, err := pathutil.NormalizePath(args[0])
	if err != nil {
		return fmt.Errorf("resolving path: %w", err)
	}

	info, statErr := os.Stat(absPath)
	if statErr != nil || !info.IsDir() {
		fmt.Printf("  Warning: %s does not appear to be a directory\n", absPath)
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

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	for _, d := range cfg.RepoDirs {
		if d == absPath {
			return fmt.Errorf("repo dir already registered: %s", absPath)
		}
	}

	if err := config.AddRepoDir(absPath); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Printf("Registered: %s\n", absPath)
	return nil
}
