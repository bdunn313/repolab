package repodir

import (
	"fmt"

	"github.com/bdunn313/repolab/internal/config"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List watched repo directories",
	RunE:  runList,
}

func runList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if len(cfg.RepoDirs) == 0 {
		fmt.Println("No watched repo directories. Add one with: repolab config repo-dir add <path>")
		return nil
	}

	for i, dir := range cfg.RepoDirs {
		count := len(config.DiscoveredRepos(dir))
		repoWord := "repos"
		if count == 1 {
			repoWord = "repo"
		}
		fmt.Printf("  %d.  %s (%d %s discovered)\n", i+1, dir, count, repoWord)
	}
	return nil
}
