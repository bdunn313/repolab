package cmd

import (
	"fmt"
	"os"

	"github.com/bdunn313/repolab/internal/config"
	igit "github.com/bdunn313/repolab/internal/git"
	"github.com/bdunn313/repolab/internal/pathutil"
	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

const (
	repoModeIndividual = "individual"
	repoModeRepoDirs   = "repo-dirs"
	repoModeBoth       = "both"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize repolab configuration",
	Long:  "Interactive setup: configure the labs directory and register repos.",
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	labsDir := cfg.LabsDir
	templatesDir := cfg.TemplatesDir
	branchFormat := cfg.BranchFormat

	fmt.Println("Welcome to repolab! Let's set things up.")
	fmt.Println()

	err = huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Labs directory").
				Description("Where should labs be created?").
				Value(&labsDir),
			huh.NewInput().
				Title("Templates directory").
				Description("Where custom templates are stored").
				Value(&templatesDir),
			huh.NewInput().
				Title("Branch format (optional)").
				Description("Go template for branch names, e.g. feat/{{.LabName}} (leave blank for default)").
				Value(&branchFormat),
		),
	).Run()
	if err != nil {
		return err
	}

	// Normalize directory paths
	if labsDir != "" {
		if normalized, err := pathutil.NormalizePath(labsDir); err == nil {
			labsDir = normalized
		}
	}
	if templatesDir != "" {
		if normalized, err := pathutil.NormalizePath(templatesDir); err == nil {
			templatesDir = normalized
		}
	}

	cfg.LabsDir = labsDir
	cfg.TemplatesDir = templatesDir
	cfg.BranchFormat = branchFormat

	// Repo registration mode
	var mode string
	err = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("How would you like to register repos?").
				Options(
					huh.NewOption("Individual repos", repoModeIndividual),
					huh.NewOption("Watched repo-dirs (auto-discover children)", repoModeRepoDirs),
					huh.NewOption("Both", repoModeBoth),
				).
				Value(&mode),
		),
	).Run()
	if err != nil {
		return err
	}

	if mode == repoModeIndividual || mode == repoModeBoth {
		if err := registerRepos(cfg); err != nil {
			return err
		}
	}
	if mode == repoModeRepoDirs || mode == repoModeBoth {
		if err := registerRepoDirs(cfg); err != nil {
			return err
		}
	}

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	cfgDir, _ := config.Dir()
	fmt.Printf("\nConfig saved to %s/config.toml\n", cfgDir)
	fmt.Printf("Labs directory: %s\n", cfg.LabsDir)
	fmt.Printf("Templates directory: %s\n", cfg.TemplatesDir)
	fmt.Printf("Registered repos: %d\n", len(cfg.Repos))
	fmt.Printf("Registered repo-dirs: %d\n", len(cfg.RepoDirs))

	return nil
}

// registerRepos interactively registers individual repos onto cfg.Repos.
func registerRepos(cfg *config.Config) error {
	addMore := true
	for addMore {
		var repoPath string
		var confirmed bool

		err := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Register a repo (leave blank to finish)").
					Description("Absolute path to a git repository").
					Value(&repoPath),
			),
		).Run()
		if err != nil {
			return err
		}

		if repoPath == "" {
			break
		}

		// Normalize path: expand ~, resolve absolute, canonicalize symlinks
		normalized, normErr := pathutil.NormalizePath(repoPath)
		if normErr != nil {
			fmt.Printf("  Error normalizing path: %s\n", normErr)
			continue
		}
		repoPath = normalized

		// Check for duplicates within this session
		isDup := false
		for _, r := range cfg.Repos {
			if r.Path == repoPath {
				fmt.Printf("  Skipping %s (already registered)\n", repoPath)
				isDup = true
				break
			}
		}
		if isDup {
			continue
		}

		// Verify it exists
		if _, err := os.Stat(repoPath); os.IsNotExist(err) {
			fmt.Printf("  Warning: %s does not exist\n", repoPath)
			err = huh.NewForm(
				huh.NewGroup(
					huh.NewConfirm().
						Title("Add it anyway?").
						Value(&confirmed),
				),
			).Run()
			if err != nil {
				return err
			}
			if !confirmed {
				continue
			}
		} else if !igit.IsRepo(repoPath) {
			fmt.Printf("  Warning: %s does not appear to be a git repository\n", repoPath)
			err = huh.NewForm(
				huh.NewGroup(
					huh.NewConfirm().
						Title("Add it anyway?").
						Value(&confirmed),
				),
			).Run()
			if err != nil {
				return err
			}
			if !confirmed {
				continue
			}
		}

		cfg.Repos = append(cfg.Repos, config.RepoEntry{Path: repoPath})
		fmt.Printf("  + %s\n", repoPath)

		err = huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Title("Add another repo?").
					Value(&addMore),
			),
		).Run()
		if err != nil {
			return err
		}
	}

	return nil
}

// registerRepoDirs interactively registers watched repo directories onto
// cfg.RepoDirs, reusing the same directory-existence validation as
// `config repo-dir add`. Mutates cfg in-memory rather than calling
// config.AddRepoDir, which reloads from disk and would drop the labs/templates/
// branch-format and repo edits already staged on cfg by this same run.
func registerRepoDirs(cfg *config.Config) error {
	addMore := true
	for addMore {
		var dirPath string
		var confirmed bool

		err := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Register a watched repo dir (leave blank to finish)").
					Description("Directory whose immediate git-repo children are discovered live").
					Value(&dirPath),
			),
		).Run()
		if err != nil {
			return err
		}

		if dirPath == "" {
			break
		}

		normalized, normErr := pathutil.NormalizePath(dirPath)
		if normErr != nil {
			fmt.Printf("  Error normalizing path: %s\n", normErr)
			continue
		}
		dirPath = normalized

		isDup := false
		for _, d := range cfg.RepoDirs {
			if d == dirPath {
				fmt.Printf("  Skipping %s (already registered)\n", dirPath)
				isDup = true
				break
			}
		}
		if isDup {
			continue
		}

		if info, statErr := os.Stat(dirPath); statErr != nil || !info.IsDir() {
			fmt.Printf("  Warning: %s does not appear to be a directory\n", dirPath)
			err = huh.NewForm(
				huh.NewGroup(
					huh.NewConfirm().
						Title("Add it anyway?").
						Value(&confirmed),
				),
			).Run()
			if err != nil {
				return err
			}
			if !confirmed {
				continue
			}
		}

		cfg.RepoDirs = append(cfg.RepoDirs, dirPath)
		fmt.Printf("  + %s\n", dirPath)

		err = huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Title("Add another repo-dir?").
					Value(&addMore),
			),
		).Run()
		if err != nil {
			return err
		}
	}

	return nil
}
