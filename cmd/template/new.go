package template

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/bdunn313/repolab/internal/config"
	itemplate "github.com/bdunn313/repolab/internal/template"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
	Use:   "new <name>",
	Short: "Scaffold a new custom template",
	Long: `Create a new custom template by copying the built-in multi-repo template.

The new template is placed in your configured templates_dir. If templates_dir is
not set in your config, you will be prompted for a directory.

After scaffolding, the template's .repolab.tpl.yml is opened in $EDITOR (or
$VISUAL) so you can update the name and description immediately.`,
	Args: cobra.ExactArgs(1),
	RunE: runNew,
}

func runNew(cmd *cobra.Command, args []string) error {
	name := args[0]

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// If templates_dir is not configured, prompt the user for one.
	if cfg.TemplatesDir == "" {
		var dir string
		if err := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Templates directory").
					Description("Where to store your custom templates (e.g. ~/Templates/repolab)").
					Value(&dir),
			),
		).Run(); err != nil {
			return err
		}
		if dir == "" {
			return fmt.Errorf("templates directory cannot be empty")
		}
		cfg.TemplatesDir = dir
		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("saving config: %w", err)
		}
		// Reload to pick up any home-dir expansion applied on load.
		cfg, err = config.Load()
		if err != nil {
			return err
		}
		fmt.Printf("Templates directory set to: %s\n", cfg.TemplatesDir)
	}

	destDir := filepath.Join(cfg.TemplatesDir, name)

	// Find the built-in multi-repo template as a base.
	base, err := itemplate.FindByName("multi-repo", "")
	if err != nil {
		return fmt.Errorf("finding base template: %w", err)
	}

	description := fmt.Sprintf("Custom template based on %s", base.Meta.Name)

	if err := itemplate.Scaffold(base, destDir, name, description); err != nil {
		return err
	}

	successStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))
	fmt.Println(successStyle.Render(fmt.Sprintf("\nTemplate %q created!", name)))
	fmt.Printf("  Location: %s\n\n", destDir)
	fmt.Println("Edit .repolab.tpl.yml to update the name and description.")
	fmt.Println("Modify the other files to customise your template content.")

	// Open .repolab.tpl.yml in $EDITOR / $VISUAL if set.
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = os.Getenv("VISUAL")
	}
	if editor != "" {
		metaPath := filepath.Join(destDir, ".repolab.tpl.yml")
		fmt.Printf("\nOpening %s in %s...\n", metaPath, editor)
		c := exec.Command(editor, metaPath) //nolint:gosec
		c.Stdin = os.Stdin
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			// Non-fatal: editor may not support the flag or may be unavailable.
			fmt.Printf("Note: could not open editor (%v).\n", err)
		}
	}

	return nil
}
