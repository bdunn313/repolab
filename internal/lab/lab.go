// Package lab implements the core lab lifecycle: creating labs from templates,
// listing existing labs, and tearing them down including worktree cleanup.
// Lab metadata is persisted to .repolab.yml in each lab directory.
package lab

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/bdunn313/repolab/internal/config"
	igit "github.com/bdunn313/repolab/internal/git"
	"github.com/bdunn313/repolab/internal/hooks"
	itemplate "github.com/bdunn313/repolab/internal/template"
)

// CreateOptions holds everything needed to create a lab.
type CreateOptions struct {
	Name         string
	LabsDir      string
	Template     *itemplate.Template
	RepoPaths    []string // absolute paths to repos
}

// Create sets up a new lab: renders the template, creates worktrees, writes state.
func Create(opts CreateOptions) (string, error) {
	labDir := filepath.Join(opts.LabsDir, opts.Name)

	if _, err := os.Stat(labDir); err == nil {
		return "", fmt.Errorf("lab directory already exists: %s", labDir)
	}

	if err := os.MkdirAll(labDir, 0o755); err != nil {
		return "", fmt.Errorf("creating lab directory: %w", err)
	}

	// Build repo vars and state
	var repoVars []itemplate.RepoVar
	var repoStates []RepoState

	for _, repoPath := range opts.RepoPaths {
		name := igit.RepoName(repoPath)
		worktreeRelPath := filepath.Join(opts.Template.Meta.WorktreeDir, name)
		worktreeAbsPath := filepath.Join(labDir, worktreeRelPath)
		branch := igit.BranchName(opts.Name, name)

		repoVars = append(repoVars, itemplate.RepoVar{
			Name:         name,
			Path:         repoPath,
			WorktreePath: worktreeRelPath,
			Branch:       branch,
		})
		repoStates = append(repoStates, RepoState{
			Name:         name,
			Path:         repoPath,
			WorktreePath: worktreeRelPath,
			Branch:       branch,
		})

		// Create the worktree
		if err := igit.AddWorktree(repoPath, worktreeAbsPath, branch); err != nil {
			// Best-effort cleanup on failure
			_ = os.RemoveAll(labDir)
			return "", fmt.Errorf("creating worktree for %s: %w", name, err)
		}
	}

	// Render template into lab dir
	vars := itemplate.NewVars(opts.Name, repoVars)
	if err := itemplate.Render(opts.Template, labDir, vars); err != nil {
		_ = os.RemoveAll(labDir)
		return "", fmt.Errorf("rendering template: %w", err)
	}

	// Write state file
	state := &State{
		Name:      opts.Name,
		CreatedAt: time.Now(),
		Template:  opts.Template.Meta.Name,
		Repos:     repoStates,
	}
	if err := WriteState(labDir, state); err != nil {
		return "", fmt.Errorf("writing lab state: %w", err)
	}

	_ = hooks.Run(hooks.EventPostCreate, labDir)

	return labDir, nil
}

// ListEntry is a summary of a discovered lab.
type ListEntry struct {
	Name      string
	Dir       string
	Template  string
	CreatedAt time.Time
	Repos     []RepoState
}

// List scans labsDir and returns all labs (directories with .repolab.yml).
func List(labsDir string) ([]ListEntry, error) {
	entries, err := os.ReadDir(labsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var labs []ListEntry
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(labsDir, e.Name())
		state, err := ReadState(dir)
		if err != nil {
			// Not a repolab directory, skip
			continue
		}
		labs = append(labs, ListEntry{
			Name:      state.Name,
			Dir:       dir,
			Template:  state.Template,
			CreatedAt: state.CreatedAt,
			Repos:     state.Repos,
		})
	}
	return labs, nil
}

// TeardownOptions holds parameters for tearing down a lab.
type TeardownOptions struct {
	Name    string
	LabsDir string
}

// Teardown removes a lab's worktrees, branches, and directory.
func Teardown(opts TeardownOptions) error {
	labDir := filepath.Join(opts.LabsDir, opts.Name)
	state, err := ReadState(labDir)
	if err != nil {
		return fmt.Errorf("reading lab state for %q: %w", opts.Name, err)
	}

	_ = hooks.Run(hooks.EventPreTeardown, labDir)

	var errs []error
	for _, repo := range state.Repos {
		worktreeAbsPath := filepath.Join(labDir, repo.WorktreePath)
		if err := igit.RemoveWorktree(repo.Path, worktreeAbsPath); err != nil {
			errs = append(errs, fmt.Errorf("removing worktree %s: %w", repo.Name, err))
		}
		if err := igit.DeleteBranch(repo.Path, repo.Branch); err != nil {
			errs = append(errs, fmt.Errorf("deleting branch %s: %w", repo.Branch, err))
		}
	}

	if err := os.RemoveAll(labDir); err != nil {
		errs = append(errs, fmt.Errorf("removing lab directory: %w", err))
	}

	_ = hooks.Run(hooks.EventPostTeardown, labDir)

	if len(errs) > 0 {
		return fmt.Errorf("teardown encountered errors: %v", errs)
	}
	return nil
}

// LabsDir returns the resolved labs directory from config.
func LabsDir(cfg *config.Config) string {
	return cfg.LabsDir
}
