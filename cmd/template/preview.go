package template

import (
	"fmt"
	"os"

	"github.com/bdunn313/repolab/internal/config"
	itemplate "github.com/bdunn313/repolab/internal/template"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
)

var previewCmd = &cobra.Command{
	Use:   "preview <name>",
	Short: "Preview a template's AGENTS.md",
	Args:  cobra.ExactArgs(1),
	RunE:  runPreview,
}

func runPreview(cmd *cobra.Command, args []string) error {
	tplName := args[0]

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	tpl, warnings, err := itemplate.FindByName(tplName, cfg.TemplatesDir)
	if err != nil {
		return err
	}
	itemplate.PrintWarnings(warnings)

	content, err := itemplate.ReadAgentsMD(tpl)
	if err != nil {
		return err
	}

	if isatty.IsTerminal(os.Stdout.Fd()) {
		header := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("12")).
			Render(fmt.Sprintf("AGENTS.md — %s template", tplName))
		border := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).
			Padding(0, 1)

		fmt.Println(header)
		fmt.Println(border.Render(content))
	} else {
		fmt.Print(content)
	}

	return nil
}
