package lab

import (
	"fmt"
	"path/filepath"

	"github.com/bdunn313/repolab/internal/config"
	ilab "github.com/bdunn313/repolab/internal/lab"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/spf13/cobra"
)

var reposCmd = &cobra.Command{
	Use:   "repos <lab-name>",
	Short: "List repos in a lab",
	Long:  "Display the current repo set for a lab, reading from .repolab.yml.",
	Args:  cobra.ExactArgs(1),
	RunE:  runRepos,
}

func runRepos(cmd *cobra.Command, args []string) error {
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
		fmt.Printf("Lab %q has no repos.\n", labName)
		return nil
	}

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))

	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("8"))).
		Headers("NAME", "WORKTREE PATH", "BRANCH").
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return headerStyle
			}
			return lipgloss.NewStyle()
		})

	for _, repo := range state.Repos {
		t.Row(repo.Name, repo.WorktreePath, repo.Branch)
	}

	fmt.Println(t)
	return nil
}
