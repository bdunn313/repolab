package lab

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
	createCmd.Flags().Bool("yes", false, "skip confirmation prompt")
}

// resolveRepos matches the comma-separated repo names from --repos against the
// configured repos, returning their absolute paths. It returns an error if any
// name is unknown or if the resolved list is empty.
func resolveRepos(reposFlag string, cfgRepos []config.RepoEntry) ([]string, error) {
	// Build lookup: basename -> absolute path
	lookup := make(map[string]string, len(cfgRepos))
	for _, r := range cfgRepos {
		name := igit.RepoName(r.Path)
		lookup[name] = r.Path
	}

	names := strings.Split(reposFlag, ",")
	var paths []string
	var unknown []string
	for _, raw := range names {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if p, ok := lookup[name]; ok {
			paths = append(paths, p)
		} else {
			unknown = append(unknown, name)
		}
	}

	if len(unknown) > 0 {
		available := make([]string, 0, len(lookup))
		for name := range lookup {
			available = append(available, name)
		}
		return nil, fmt.Errorf("unknown repo(s): %s\navailable repos: %s",
			strings.Join(unknown, ", "), strings.Join(available, ", "))
	}

	if len(paths) == 0 {
		return nil, fmt.Errorf("no repos specified — provide at least one repo name")
	}

	return paths, nil
}

func runCreate(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if len(cfg.Repos) == 0 {
		return fmt.Errorf("no repos registered — run `repolab init` first")
	}

	reposFlag, _ := cmd.Flags().GetString("repos")
	templateFlag, _ := cmd.Flags().GetString("template")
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
		selectedRepoPaths, err = resolveRepos(reposFlag, cfg.Repos)
		if err != nil {
			return err
		}
	} else {
		repoOptions := make([]huh.Option[string], 0, len(cfg.Repos))
		for _, r := range cfg.Repos {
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

	// Resolve selected template (populates Base for inherited templates)
	selectedTpl, _, err := itemplate.FindByName(selectedTplName, cfg.TemplatesDir)
	if err != nil {
		return fmt.Errorf("loading template: %w", err)
	}

	// Build preview vars from the selected repos (no worktrees yet — preview only)
	previewRepos := make([]itemplate.RepoVar, 0, len(selectedRepoPaths))
	for _, repoPath := range selectedRepoPaths {
		name := igit.RepoName(repoPath)
		worktreeRelPath := filepath.Join(selectedTpl.Meta.WorktreeDir, name)
		branch := igit.BranchName(labName, name)
		previewRepos = append(previewRepos, itemplate.RepoVar{
			Name:         name,
			Path:         repoPath,
			WorktreePath: worktreeRelPath,
			Branch:       branch,
		})
	}
	previewVars := itemplate.NewVars(labName, previewRepos)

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
		Name:      labName,
		LabsDir:   cfg.LabsDir,
		Template:  selectedTpl,
		RepoPaths: selectedRepoPaths,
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
