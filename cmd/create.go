package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/bdunn313/repolab/internal/config"
	igit "github.com/bdunn313/repolab/internal/git"
	ilab "github.com/bdunn313/repolab/internal/lab"
	itemplate "github.com/bdunn313/repolab/internal/template"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new lab",
	Args:  cobra.MaximumNArgs(1),
	RunE:  runCreate,
}

func init() {
	createCmd.Flags().StringP("repos", "r", "", "comma-separated list of repo names to include (bypasses interactive selection)")
	createCmd.Flags().StringP("template", "t", "", "template name to use (bypasses interactive selection)")
	createCmd.Flags().String("branch", "", "branch name template (overrides config branch_format)")
	createCmd.Flags().Bool("yes", false, "skip confirmation prompt")
	createCmd.Flags().StringArray("var", nil, "set custom template variable (key=value, repeatable)")
}

// resolveRepos matches the comma-separated repo names from --repos against the
// configured repos, returning their absolute paths. It returns an error if any
// name is unknown, the resolved list is empty, or repo names are ambiguous.
func resolveRepos(reposFlag string, cfgRepos []config.RepoEntry) ([]string, error) {
	return config.ResolveRepoNames(reposFlag, cfgRepos)
}

func runCreate(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if len(cfg.ResolvedRepos) == 0 {
		return fmt.Errorf("no repos registered — run `repolab init` first")
	}

	reposFlag, _ := cmd.Flags().GetString("repos")
	templateFlag, _ := cmd.Flags().GetString("template")
	branchFlag, _ := cmd.Flags().GetString("branch")
	yesFlag, _ := cmd.Flags().GetBool("yes")

	// Determine lab name
	labName := ""
	if len(args) == 1 {
		labName = args[0]
	} else {
		err = huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Lab name").
					Description("A short identifier for this lab (e.g. auth-refactor)").
					Value(&labName),
			),
		).Run()
		if err != nil {
			return err
		}
	}
	if err := igit.ValidateLabName(labName); err != nil {
		return err
	}

	// Select repos — flag or interactive
	var selectedRepoPaths []string
	if reposFlag != "" {
		selectedRepoPaths, err = resolveRepos(reposFlag, cfg.ResolvedRepos)
		if err != nil {
			return err
		}
	} else {
		repoOptions := make([]huh.Option[string], 0, len(cfg.ResolvedRepos))
		for _, r := range cfg.ResolvedRepos {
			repoOptions = append(repoOptions, huh.NewOption(
				fmt.Sprintf("%-30s %s", filepath.Base(r.Path), r.Path),
				r.Path,
			))
		}

		err = huh.NewForm(
			huh.NewGroup(
				huh.NewMultiSelect[string]().
					Title("Select repos to include").
					Options(repoOptions...).
					Value(&selectedRepoPaths),
			),
		).Run()
		if err != nil {
			return err
		}
		if len(selectedRepoPaths) == 0 {
			return fmt.Errorf("at least one repo must be selected")
		}
	}

	// Select template — flag or interactive
	var selectedTplName string
	if templateFlag != "" {
		selectedTplName = templateFlag
	} else {
		templates, tplWarnings, err := itemplate.List(cfg.TemplatesDir)
		if err != nil {
			return fmt.Errorf("loading templates: %w", err)
		}
		itemplate.PrintWarnings(tplWarnings)
		if len(templates) == 0 {
			return fmt.Errorf("no templates found")
		}

		tplOptions := make([]huh.Option[string], 0, len(templates))
		for _, t := range templates {
			label := fmt.Sprintf("%-20s %s", t.Meta.Name, t.Meta.Description)
			tplOptions = append(tplOptions, huh.NewOption(label, t.Meta.Name))
		}

		err = huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title("Select a template").
					Options(tplOptions...).
					Value(&selectedTplName),
			),
		).Run()
		if err != nil {
			return err
		}
	}

	varFlags, _ := cmd.Flags().GetStringArray("var")

	// Resolve selected template (populates Base for inherited templates)
	selectedTpl, _, err := itemplate.FindByName(selectedTplName, cfg.TemplatesDir)
	if err != nil {
		return fmt.Errorf("loading template: %w", err)
	}

	// Collect custom variable values
	customVars, err := collectCustomVars(selectedTpl, varFlags, yesFlag)
	if err != nil {
		return err
	}

	// Resolve branch format: --branch flag > config > default.
	branchFormat := branchFlag
	if branchFormat == "" {
		branchFormat = cfg.BranchFormat
	}

	// Build preview vars using the same logic as lab creation (handles multi-env).
	previewVars := ilab.BuildVars(labName, selectedRepoPaths, selectedTpl, branchFormat, customVars)
	previewVars.Custom = customVars

	agentsMD, err := itemplate.RenderFileToString(selectedTpl, "AGENTS.md", previewVars)
	if err != nil {
		return fmt.Errorf("rendering AGENTS.md preview: %w", err)
	}

	if agentsMD != "" && !yesFlag {
		headerStyle := lipgloss.NewStyle().Bold(true).Underline(true)
		borderStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).
			Padding(0, 1)
		fmt.Println()
		fmt.Println(headerStyle.Render("AGENTS.md preview"))
		fmt.Println(borderStyle.Render(agentsMD))

		var confirmed bool
		if err := huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Title("Create lab with this configuration?").
					Value(&confirmed),
			),
		).Run(); err != nil {
			return err
		}
		if !confirmed {
			fmt.Println("Aborted.")
			return nil
		}
	}

	// Create the lab
	fmt.Printf("\nCreating lab %q...\n", labName)
	labDir, err := ilab.Create(ilab.CreateOptions{
		Name:         labName,
		LabsDir:      cfg.LabsDir,
		Template:     selectedTpl,
		RepoPaths:    selectedRepoPaths,
		CustomVars:   customVars,
		BranchFormat: branchFormat,
	})
	if err != nil {
		return err
	}

	style := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))
	fmt.Println(style.Render("\nLab created successfully!"))
	fmt.Printf("  Location: %s\n", labDir)
	fmt.Printf("  cd %s\n", labDir)

	return nil
}

// parseVarFlags parses --var key=value flags into a map.
func parseVarFlags(flags []string) (map[string]string, error) {
	result := make(map[string]string, len(flags))
	for _, f := range flags {
		parts := strings.SplitN(f, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid --var format %q: expected key=value", f)
		}
		result[parts[0]] = parts[1]
	}
	return result, nil
}

// collectCustomVars gathers values for template-declared custom variables.
// Values come from --var flags first, then interactive prompts (unless --yes).
// In --yes mode, defaults are used; variables without defaults produce an error.
func collectCustomVars(tpl *itemplate.Template, varFlags []string, yesMode bool) (map[string]string, error) {
	// Resolve variables (with inheritance merge if applicable)
	varSpecs := tpl.Meta.Variables
	if tpl.Base != nil {
		varSpecs = itemplate.MergeVariables(tpl.Base.Meta.Variables, varSpecs)
	}

	if len(varSpecs) == 0 {
		return nil, nil
	}

	flagVals, err := parseVarFlags(varFlags)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string, len(varSpecs))

	// Pre-fill from flags and defaults
	for _, spec := range varSpecs {
		if v, ok := flagVals[spec.Name]; ok {
			result[spec.Name] = v
		} else if yesMode {
			result[spec.Name] = spec.Default
		}
	}

	// In --yes mode, we're done (defaults applied above)
	if yesMode {
		return result, nil
	}

	// Build interactive prompts for variables not provided via --var
	var fields []huh.Field
	// We need stable pointers for huh values — allocate one string per variable
	vals := make([]string, len(varSpecs))
	needsPrompt := make([]int, 0)

	for i, spec := range varSpecs {
		if _, ok := flagVals[spec.Name]; ok {
			continue // already provided via --var
		}
		vals[i] = spec.Default
		needsPrompt = append(needsPrompt, i)

		typ := spec.Type
		if typ == "" {
			typ = "string"
		}

		switch typ {
		case "select":
			opts := make([]huh.Option[string], 0, len(spec.Options))
			for _, o := range spec.Options {
				opts = append(opts, huh.NewOption(o, o))
			}
			fields = append(fields, huh.NewSelect[string]().
				Title(spec.Description).
				Options(opts...).
				Value(&vals[i]))
		default: // "string"
			fields = append(fields, huh.NewInput().
				Title(spec.Description).
				Value(&vals[i]))
		}
	}

	if len(fields) > 0 {
		if err := huh.NewForm(huh.NewGroup(fields...)).Run(); err != nil {
			return nil, err
		}
		for _, idx := range needsPrompt {
			result[varSpecs[idx].Name] = vals[idx]
		}
	}

	return result, nil
}
