package lab

import (
	"errors"
	"fmt"
	"strings"

	"github.com/bdunn313/repolab/internal/config"
	igit "github.com/bdunn313/repolab/internal/git"
	ilab "github.com/bdunn313/repolab/internal/lab"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var teardownForce bool

var teardownCmd = &cobra.Command{
	Use:   "teardown <name>",
	Short: "Tear down a lab (removes worktrees and lab directory)",
	Args:  cobra.ExactArgs(1),
	RunE:  runTeardown,
}

func init() {
	teardownCmd.Flags().BoolVarP(&teardownForce, "force", "f", false,
		"Skip safety checks and remove lab directory even if worktree removal fails")
}

func runTeardown(cmd *cobra.Command, args []string) error {
	labName := args[0]

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	warn := lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	fmt.Println(warn.Render(fmt.Sprintf("This will remove the lab %q and all its git worktrees.", labName)))

	var confirmed bool
	err = huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Are you sure?").
				Value(&confirmed),
		),
	).Run()
	if err != nil {
		return err
	}

	if !confirmed {
		fmt.Println("Aborted.")
		return nil
	}

	fmt.Printf("Tearing down lab %q...\n", labName)
	err = ilab.Teardown(ilab.TeardownOptions{
		Name:    labName,
		LabsDir: cfg.LabsDir,
		Force:   teardownForce,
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
			return ilab.Teardown(ilab.TeardownOptions{
				Name:    labName,
				LabsDir: cfg.LabsDir,
				Force:   true,
			})
		}

		var incomplete *ilab.ErrTeardownIncomplete
		if errors.As(err, &incomplete) {
			warn := lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
			fmt.Println(warn.Render("teardown incomplete — one or more worktrees could not be removed."))
			fmt.Println("The lab state file has been preserved. You can:")
			fmt.Printf("  • Resolve the issue and retry:                    repolab lab teardown %s\n", labName)
			fmt.Printf("  • Force removal (may leave dangling git entries): repolab lab teardown %s --force\n", labName)
			return err
		}

		return err
	}

	style := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))
	fmt.Println(style.Render(fmt.Sprintf("Lab %q torn down successfully.", labName)))
	return nil
}

// renderWorktreeWarnings prints a formatted warning block for dirty worktrees.
func renderWorktreeWarnings(statuses []igit.WorktreeStatus) {
	warn := lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	danger := lipgloss.NewStyle().Foreground(lipgloss.Color("9"))

	fmt.Println(warn.Render("Warning: the following worktrees have unresolved work:"))
	fmt.Println()

	indent := "    "
	for _, s := range statuses {
		fmt.Printf("  %s\n", s.RepoName)
		if s.UncommittedFiles {
			fmt.Println(danger.Render(indent + "✗ uncommitted changes"))
		}
		if s.NoUpstream {
			fmt.Println(danger.Render(indent + "✗ branch has no upstream (never pushed)"))
		}
		if len(s.UnmergedCommits) > 0 {
			fmt.Println(danger.Render(fmt.Sprintf(indent+"✗ %d unmerged commit(s) ahead of remote:", len(s.UnmergedCommits))))
			for _, c := range s.UnmergedCommits {
				fmt.Printf("%s    %s\n", indent, strings.TrimSpace(c))
			}
		}
		if len(s.OutOfDateCommits) > 0 {
			fmt.Println(danger.Render(fmt.Sprintf(indent+"✗ %d commit(s) on upstream not yet pulled:", len(s.OutOfDateCommits))))
			for _, c := range s.OutOfDateCommits {
				fmt.Printf("%s    %s\n", indent, strings.TrimSpace(c))
			}
		}
		fmt.Println()
	}

	fmt.Println(warn.Render("Proceeding will permanently discard this work."))
	fmt.Println()
}
