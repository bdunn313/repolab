package lab

import (
	"fmt"

	"github.com/bdunn313/repolab/internal/config"
	ilab "github.com/bdunn313/repolab/internal/lab"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var teardownCmd = &cobra.Command{
	Use:   "teardown <name>",
	Short: "Tear down a lab (removes worktrees and lab directory)",
	Args:  cobra.ExactArgs(1),
	RunE:  runTeardown,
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
	if err := ilab.Teardown(ilab.TeardownOptions{
		Name:    labName,
		LabsDir: cfg.LabsDir,
	}); err != nil {
		return err
	}

	style := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))
	fmt.Println(style.Render(fmt.Sprintf("Lab %q torn down successfully.", labName)))
	return nil
}
