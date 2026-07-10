package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/bdunn313/repolab/internal/config"
	ilab "github.com/bdunn313/repolab/internal/lab"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var addRepoCmd = &cobra.Command{
	Use:   "add-repo <lab-name>",
	Short: "Add repos to an existing lab",
	Args:  cobra.ExactArgs(1),
	RunE:  runAddRepo,
}

func runAddRepo(cmd *cobra.Command, args []string) error {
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

	// Filter out repos already in the lab.
	inLab := make(map[string]bool, len(state.Repos))
	for _, r := range state.Repos {
		inLab[r.Path] = true
	}

	var available []config.RepoEntry
	for _, r := range cfg.ResolvedRepos {
		if !inLab[r.Path] {
			available = append(available, r)
		}
	}

	if len(available) == 0 {
		fmt.Println("All registered repos are already in this lab.")
		return nil
	}

	repoOptions := make([]huh.Option[string], 0, len(available))
	for _, r := range available {
		repoOptions = append(repoOptions, huh.NewOption(
			fmt.Sprintf("%-30s %s", filepath.Base(r.Path), r.Path),
			r.Path,
		))
	}

	var selectedRepoPaths []string
	err = huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Select repos to add").
				Options(repoOptions...).
				Value(&selectedRepoPaths),
		),
	).Run()
	if err != nil {
		return err
	}
	if len(selectedRepoPaths) == 0 {
		return fmt.Errorf("no repos selected")
	}

	for _, repoPath := range selectedRepoPaths {
		fmt.Printf("Adding repo %q...\n", filepath.Base(repoPath))
		if err := ilab.AddRepo(ilab.AddRepoOptions{
			LabDir:   labDir,
			RepoPath: repoPath,
		}); err != nil {
			return err
		}
	}

	style := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))
	fmt.Println(style.Render("\nRepos added successfully!"))
	if len(state.Environments) > 0 {
		fmt.Printf("\nNote: This is a multi-environment lab. A worktree was created in each environment (%s).\n",
			strings.Join(state.Environments, ", "))
	}
	fmt.Printf("\nNote: AGENTS.md reflects the repo set at lab creation time and was not updated.\n")
	fmt.Printf("Run 'repolab repos %s' to see the current live state.\n", labName)
	return nil
}
