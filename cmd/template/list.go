package template

import (
	"fmt"

	"github.com/bdunn313/repolab/internal/config"
	itemplate "github.com/bdunn313/repolab/internal/template"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available templates",
	RunE:  runList,
}

func runList(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	templates, warnings, err := itemplate.List(cfg.TemplatesDir)
	if err != nil {
		return err
	}
	itemplate.PrintWarnings(warnings)

	if len(templates) == 0 {
		fmt.Println("No templates found.")
		return nil
	}

	embeddedNames, err := itemplate.EmbeddedNames()
	if err != nil {
		return err
	}

	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))

	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("8"))).
		Headers("NAME", "DESCRIPTION").
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return headerStyle
			}
			return lipgloss.NewStyle()
		})

	for _, tpl := range templates {
		source := "built-in"
		if tpl.Dir != "" {
			source = "user"
			if embeddedNames[tpl.Meta.Name] {
				source = "user, overrides built-in"
			}
		}
		t.Row(tpl.Meta.Name, fmt.Sprintf("%s [%s]", tpl.Meta.Description, source))
	}

	fmt.Println(t)
	return nil
}
