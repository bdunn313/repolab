package lab

import (
	"fmt"
	"strings"

	"github.com/bdunn313/repolab/internal/config"
	ilab "github.com/bdunn313/repolab/internal/lab"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all labs",
	RunE:  runList,
}

func runList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	labs, err := ilab.List(cfg.LabsDir)
	if err != nil {
		return err
	}

	if len(labs) == 0 {
		fmt.Printf("No labs found in %s\n", cfg.LabsDir)
		fmt.Println("Create one with: repolab lab create")
		return nil
	}

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))

	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("8"))).
		Headers("NAME", "TEMPLATE", "REPOS", "CREATED").
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return headerStyle
			}
			return lipgloss.NewStyle()
		})

	for _, lab := range labs {
		repoNames := make([]string, 0, len(lab.Repos))
		for _, r := range lab.Repos {
			repoNames = append(repoNames, r.Name)
		}
		t.Row(
			lab.Name,
			lab.Template,
			strings.Join(repoNames, ", "),
			lab.CreatedAt.Format("2006-01-02"),
		)
	}

	fmt.Println(t)
	return nil
}
