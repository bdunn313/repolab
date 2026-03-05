package lab

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/bdunn313/repolab/internal/config"
	ilab "github.com/bdunn313/repolab/internal/lab"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var removeRepoForce bool

var removeRepoCmd = &cobra.Command{
	Use:   "remove-repo <lab-name>",
	Short: "Remove repos from an existing lab",
	Args:  cobra.ExactArgs(1),
	RunE:  runRemoveRepo,
}

func init() {
	removeRepoCmd.Flags().BoolVarP(&removeRepoForce, "force", "f", false,
		"Skip safety checks and remove worktrees even if work may be lost")
}

func runRemoveRepo(cmd *cobra.Command, args []string) error {
	labName := args[0]

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	labDir := filepath.Join(cfg.LabsDir, labName)
	state, err := ilab.ReadState(labDir)
	if err != nil {
		return fmt.Errorf("lab %q not found: %w", labName, err)
	}

	if len(state.Repos) == 0 {
		fmt.Println("No repos in this lab.")
		return nil
	}

	repoOptions := make([]huh.Option[string], 0, len(state.Repos))
	for _, r := range state.Repos {
		repoOptions = append(repoOptions, huh.NewOption(
			fmt.Sprintf("%-30s %s", r.Name, r.Path),
			r.Name,
		))
	}

	var selectedRepoNames []string
	err = huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Select repos to remove").
				Description("Selected repos will have their worktrees and branches deleted.").
				Options(repoOptions...).
				Value(&selectedRepoNames),
		),
	).Run()
	if err != nil {
		return err
	}
	if len(selectedRepoNames) == 0 {
		return fmt.Errorf("no repos selected")
	}

	var confirmed bool
	err = huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(fmt.Sprintf("Remove %d repo(s) from %q?", len(selectedRepoNames), labName)).
				Description("This will delete worktrees and branches. This cannot be undone.").
				Value(&confirmed),
		),
	).Run()
	if err != nil {
		return err
	}
	if !confirmed {
		fmt.Println("Cancelled.")
		return nil
	}

	fmt.Printf("Removing %d repo(s) from lab %q...\n", len(selectedRepoNames), labName)
	err = ilab.RemoveRepo(ilab.RemoveRepoOptions{
		LabDir:    labDir,
		RepoNames: selectedRepoNames,
		Force:     removeRepoForce,
	})

	if err != nil {
		var unsafe *ilab.ErrUnsafeWorktrees
		if errors.As(err, &unsafe) {
			renderWorktreeWarnings(unsafe.Statuses)

			var forceConfirmed bool
			formErr := huh.NewForm(
				huh.NewGroup(
					huh.NewConfirm().
						Title("Proceed anyway and discard unmerged work?").
						Value(&forceConfirmed),
				),
			).Run()
			if formErr != nil {
				return formErr
			}
			if !forceConfirmed {
				fmt.Println("Aborted.")
				return nil
			}

			// Re-run with Force: true
			err = ilab.RemoveRepo(ilab.RemoveRepoOptions{
				LabDir:    labDir,
				RepoNames: selectedRepoNames,
				Force:     true,
			})
			if err != nil {
				return err
			}
		}

		if err != nil {
			var incomplete *ilab.ErrRemoveRepoIncomplete
			if errors.As(err, &incomplete) {
				warn := lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
				fmt.Println(warn.Render("remove-repo completed with errors."))
				fmt.Println("Successful removals were persisted; some repos may still require cleanup.")
				fmt.Printf("Retry after resolving issues: repolab lab remove-repo %s\n", labName)
				fmt.Printf("Force safety-check bypass only: repolab lab remove-repo %s --force\n", labName)
				return err
			}

			return err
		}
	}

	style := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))
	fmt.Println(style.Render("\nRepos removed successfully!"))
	fmt.Printf("\nNote: AGENTS.md reflects the repo set at lab creation time and was not updated.\n")
	fmt.Printf("Run 'repolab lab repos %s' to see the current live state.\n", labName)
	return nil
}
