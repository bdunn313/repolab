package repodir

import (
	"fmt"

	"github.com/bdunn313/repolab/internal/config"
	ilab "github.com/bdunn313/repolab/internal/lab"
	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "Remove a watched repo directory",
	Long:  "Interactively remove a watched directory from the registry. Does not affect the repos discovered under it.",
	RunE:  runRemove,
}

func runRemove(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if len(cfg.RepoDirs) == 0 {
		fmt.Println("No watched repo directories registered.")
		return nil
	}

	options := make([]huh.Option[string], 0, len(cfg.RepoDirs))
	for _, d := range cfg.RepoDirs {
		options = append(options, huh.NewOption(d, d))
	}

	var selectedDir string
	err = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Select a watched repo directory to remove").
				Description("Removes the directory from the watch list only — discovered repos are unaffected.").
				Options(options...).
				Value(&selectedDir),
		),
	).Run()
	if err != nil {
		return err
	}

	// Warn if any repo discovered under this dir is used in an active lab.
	discovered := config.DiscoveredRepos(selectedDir)
	if len(discovered) > 0 {
		discoveredPaths := make(map[string]bool, len(discovered))
		for _, r := range discovered {
			discoveredPaths[r.Path] = true
		}

		labs, err := ilab.List(cfg.LabsDir)
		if err == nil {
			var usingLabs []string
			for _, lab := range labs {
				for _, r := range lab.Repos {
					if discoveredPaths[r.Path] {
						usingLabs = append(usingLabs, lab.Name)
						break
					}
				}
			}
			if len(usingLabs) > 0 {
				fmt.Printf("Warning: repos discovered under this directory are currently used in the following labs:\n")
				for _, name := range usingLabs {
					fmt.Printf("  - %s\n", name)
				}
				fmt.Println("Removing the watched directory will not affect existing labs.")
			}
		}
	}

	if err := config.RemoveRepoDir(selectedDir); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Printf("Removed: %s\n", selectedDir)
	return nil
}
