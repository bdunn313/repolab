package repo

import (
	"fmt"

	"github.com/bdunn313/repolab/internal/config"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List registered repos",
	RunE:  runList,
}

func runList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if len(cfg.ResolvedRepos) == 0 {
		fmt.Println("No repos registered. Add one with: repolab config repo add <path>")
		return nil
	}

	for i, r := range cfg.ResolvedRepos {
		fmt.Printf("  %d.  %s\n", i+1, r.Path)
	}
	return nil
}
