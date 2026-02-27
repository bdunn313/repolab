package repo

import (
	"fmt"

	"github.com/bdunn313/repolab/internal/config"
	ilab "github.com/bdunn313/repolab/internal/lab"
	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a registered repo",
	Long:  "Interactively remove a repo from the global registry. Does not delete worktrees.",
	RunE:  runRemove,
}

func runRemove(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if len(cfg.Repos) == 0 {
		fmt.Println("No repos registered.")
		return nil
	}

	options := make([]huh.Option[string], 0, len(cfg.Repos))
	for _, r := range cfg.Repos {
		options = append(options, huh.NewOption(r.Path, r.Path))
	}

	var selectedPath string
	err = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select a repo to remove").
				Description("Removes the repo from the registry only — does not delete worktrees.").
				Options(options...).
				Value(&selectedPath),
		),
	).Run()
	if err != nil {
		return err
	}

	// Warn if the repo is used in any active lab.
	labs, err := ilab.List(cfg.LabsDir)
	if err == nil {
		var usingLabs []string
		for _, lab := range labs {
			for _, r := range lab.Repos {
				if r.Path == selectedPath {
					usingLabs = append(usingLabs, lab.Name)
					break
				}
			}
		}
		if len(usingLabs) > 0 {
			fmt.Printf("Warning: this repo is currently used in the following labs:\n")
			for _, name := range usingLabs {
				fmt.Printf("  - %s\n", name)
			}
			fmt.Println("Removing from the registry will not affect existing labs.")
		}
	}

	if err := config.RemoveRepo(selectedPath); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Printf("Removed: %s\n", selectedPath)
	return nil
}
