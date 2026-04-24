package template

import (
	"fmt"
	"os"

	"github.com/bdunn313/repolab/internal/config"
	ilab "github.com/bdunn313/repolab/internal/lab"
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

	sampleRepoPaths := []string{"/example/repo-a", "/example/repo-b"}
	sampleVars := ilab.BuildVars("example-lab", sampleRepoPaths, tpl, cfg.BranchFormat, sampleCustomVars(tpl))
	sampleVars.Custom = sampleCustomVars(tpl)

	content, err := itemplate.RenderFileToString(tpl, "AGENTS.md", sampleVars)
	if err != nil {
		return fmt.Errorf("rendering AGENTS.md preview: %w", err)
	}
	if content == "" {
		return fmt.Errorf("template %q has no AGENTS.md", tplName)
	}

	if isatty.IsTerminal(os.Stdout.Fd()) {
		header := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("12")).
			Render(fmt.Sprintf("AGENTS.md — %s template (preview)", tplName))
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

func sampleCustomVars(tpl *itemplate.Template) map[string]string {
	var specs []itemplate.VarSpec
	if tpl.Base != nil {
		specs = itemplate.MergeVariables(tpl.Base.Meta.Variables, tpl.Meta.Variables)
	} else {
		specs = tpl.Meta.Variables
	}
	result := make(map[string]string, len(specs))
	for _, v := range specs {
		result[v.Name] = v.Default
	}
	return result
}
