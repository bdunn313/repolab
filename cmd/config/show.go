package config

import (
	"fmt"

	"github.com/bdunn313/repolab/internal/config"
	"github.com/spf13/cobra"
)

var showCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE:  runShow,
}

func runShow(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	templatesDir := cfg.TemplatesDir
	if templatesDir == "" {
		templatesDir = "(using built-in)"
	}

	fmt.Printf("Labs directory:   %s\n", cfg.LabsDir)
	fmt.Printf("Templates dir:    %s\n", templatesDir)
	fmt.Println()

	if len(cfg.ResolvedRepos) == 0 {
		fmt.Println("Registered repos: (none)")
	} else {
		fmt.Println("Registered repos:")
		for i, r := range cfg.ResolvedRepos {
			fmt.Printf("  %d.  %s\n", i+1, r.Path)
		}
	}

	return nil
}
