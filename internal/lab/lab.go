// Package lab implements the core lab lifecycle: creating labs from templates,
// listing existing labs, and tearing them down including worktree cleanup.
// Lab metadata is persisted to .repolab.yml in each lab directory.
package lab

import (
	"errors"
	"fmt"
	"os"
	osexec "os/exec"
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

	// Track successfully-created worktrees so they can be rolled back on failure.
	type worktreeRecord struct {
		repoPath, worktreePath, branch string
	}
	var created []worktreeRecord

	cleanupAll := func() {
		for _, w := range created {
			if err := igit.RemoveWorktree(w.repoPath, w.worktreePath); err != nil {
				fmt.Fprintf(os.Stderr, "warning: rollback: removing worktree %s: %v\n", w.worktreePath, err)
			}
			if err := igit.DeleteBranch(w.repoPath, w.branch); err != nil {
				fmt.Fprintf(os.Stderr, "warning: rollback: deleting branch %s: %v\n", w.branch, err)
			}
		}
		_ = os.RemoveAll(labDir)
	}

	// Build repo vars and state — two modes: single-env (default) and multi-env (A/B).
	var repoVars []itemplate.RepoVar
	var repoStates []RepoState
	var envVars []itemplate.EnvVar

	if len(opts.Template.Meta.Environments) > 0 {
		// Multi-environment mode: create one worktree per repo per environment.
		for _, env := range opts.Template.Meta.Environments {
			var envRepoVars []itemplate.RepoVar
			for _, repoPath := range opts.RepoPaths {
				name := igit.RepoName(repoPath)
				worktreeRelPath := filepath.Join(env.WorktreeDir, name)
				worktreeAbsPath := filepath.Join(labDir, worktreeRelPath)
				branch := igit.EnvBranchName(opts.Name, env.Name, name)

				envRepoVars = append(envRepoVars, itemplate.RepoVar{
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
					Environment:  env.Name,
				})

				if err := igit.AddWorktree(repoPath, worktreeAbsPath, branch); err != nil {
					cleanupAll()
					return "", fmt.Errorf("creating worktree for %s in env %s: %w", name, env.Name, err)
				}
				created = append(created, worktreeRecord{repoPath, worktreeAbsPath, branch})
			}
			envVars = append(envVars, itemplate.EnvVar{Name: env.Name, Repos: envRepoVars})
		}
	} else {
		// Single-environment mode: one worktree per repo under WorktreeDir.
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

			if err := igit.AddWorktree(repoPath, worktreeAbsPath, branch); err != nil {
				cleanupAll()
				return "", fmt.Errorf("creating worktree for %s: %w", name, err)
			}
			created = append(created, worktreeRecord{repoPath, worktreeAbsPath, branch})
		}
	}

	// Render template into lab dir
	vars := itemplate.NewVars(opts.Name, repoVars)
	vars.Environments = envVars
	if err := itemplate.Render(opts.Template, labDir, vars); err != nil {
		cleanupAll()
		return "", fmt.Errorf("rendering template: %w", err)
	}

	// Collect environment names if multi-env.
	var envNames []string
	for _, env := range opts.Template.Meta.Environments {
		envNames = append(envNames, env.Name)
	}

	// Write state file
	state := &State{
		Name:         opts.Name,
		CreatedAt:    time.Now(),
		Template:     opts.Template.Meta.Name,
		WorktreeDir:  opts.Template.Meta.WorktreeDir,
		Environments: envNames,
		Repos:        repoStates,
	}
	if err := WriteState(labDir, state); err != nil {
		cleanupAll()
		return "", fmt.Errorf("writing lab state: %w", err)
	}

	if opts.Template.Meta.PostInit != "" {
		if err := runPostInit(opts.Template.Meta.PostInit, labDir, opts.Name); err != nil {
			fmt.Fprintf(os.Stderr, "warning: post_init script %q failed: %v\n", opts.Template.Meta.PostInit, err)
		}
	}

	hooks.Run(hooks.EventPostCreate, labDir)

	return labDir, nil
}

// runPostInit executes the post_init script that was copied into the lab directory
// during template rendering. The script runs with labDir as its working directory
// and receives REPOLAB_LAB_NAME and REPOLAB_LAB_DIR as environment variables.
// A non-zero exit is surfaced as an error but does not abort lab creation.
func runPostInit(scriptRelPath, labDir, labName string) error {
	scriptPath := filepath.Join(labDir, scriptRelPath)
	cmd := osexec.Command(scriptPath)
	cmd.Dir = labDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(),
		"REPOLAB_LAB_NAME="+labName,
		"REPOLAB_LAB_DIR="+labDir,
	)
	return cmd.Run()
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

// ErrUnsafeWorktrees is returned when safety checks find potential data loss.
// The Statuses field contains per-repo details.
type ErrUnsafeWorktrees struct {
	Statuses []igit.WorktreeStatus
}

func (e *ErrUnsafeWorktrees) Error() string {
	return "one or more worktrees have uncommitted or unmerged work"
}

// ErrTeardownIncomplete is returned when Teardown fails to remove one or more
// worktrees and Force is false. The lab state file is preserved so the user
// can inspect the problem and retry, or re-run with --force.
type ErrTeardownIncomplete struct {
	Errs []error
}

func (e *ErrTeardownIncomplete) Error() string {
	return fmt.Sprintf("teardown incomplete; state file preserved for retry: %s", errors.Join(e.Errs...))
}

func (e *ErrTeardownIncomplete) Unwrap() []error {
	return e.Errs
}

// CheckTeardownSafety inspects each repo's worktree for uncommitted work,
// unpublished branches, unmerged commits, and out-of-date state.
// It returns one WorktreeStatus per repo; callers can test IsClean() on each.
func CheckTeardownSafety(labDir string, repos []RepoState) ([]igit.WorktreeStatus, error) {
	var statuses []igit.WorktreeStatus
	for _, repo := range repos {
		worktreeAbsPath := filepath.Join(labDir, repo.WorktreePath)
		s, err := igit.CheckWorktree(repo.Path, worktreeAbsPath, repo.Branch)
		if err != nil {
			return nil, fmt.Errorf("checking %s: %w", repo.Name, err)
		}
		statuses = append(statuses, s)
	}
	return statuses, nil
}

// TeardownOptions holds parameters for tearing down a lab.
type TeardownOptions struct {
	Name    string
	LabsDir string
	Force   bool
}

// Teardown removes a lab's worktrees, branches, and directory.
func Teardown(opts TeardownOptions) error {
	labDir := filepath.Join(opts.LabsDir, opts.Name)
	state, err := ReadState(labDir)
	if err != nil {
		return fmt.Errorf("reading lab state for %q: %w", opts.Name, err)
	}

	hooks.Run(hooks.EventPreTeardown, labDir)

	if !opts.Force {
		statuses, err := CheckTeardownSafety(labDir, state.Repos)
		if err != nil {
			return fmt.Errorf("safety check failed: %w", err)
		}
		var dirty []igit.WorktreeStatus
		for _, s := range statuses {
			if !s.IsClean() {
				dirty = append(dirty, s)
			}
		}
		if len(dirty) > 0 {
			return &ErrUnsafeWorktrees{Statuses: dirty}
		}
	}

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

	if len(errs) > 0 && !opts.Force {
		// State file is preserved — user can inspect and retry or use --force.
		return &ErrTeardownIncomplete{Errs: errs}
	}

	if err := os.RemoveAll(labDir); err != nil {
		errs = append(errs, fmt.Errorf("removing lab directory: %w", err))
	}

	hooks.Run(hooks.EventPostTeardown, labDir)

	if len(errs) > 0 {
		return fmt.Errorf("teardown encountered errors: %w", errors.Join(errs...))
	}
	return nil
}

// LabsDir returns the resolved labs directory from config.
func LabsDir(cfg *config.Config) string {
	return cfg.LabsDir
}

// AddRepoOptions holds parameters for adding a repo to an existing lab.
type AddRepoOptions struct {
	LabDir   string
	RepoPath string
}

// AddRepo creates a new worktree for repoPath inside an existing lab and updates state.
// For multi-environment labs, it creates one worktree per environment.
func AddRepo(opts AddRepoOptions) error {
	state, err := ReadState(opts.LabDir)
	if err != nil {
		return fmt.Errorf("reading lab state: %w", err)
	}

	name := igit.RepoName(opts.RepoPath)

	if len(state.Environments) > 0 {
		// Multi-environment mode: one worktree per environment.
		for _, envName := range state.Environments {
			envWorktreeDir := inferEnvWorktreeDir(state.Repos, envName)
			worktreeRelPath := filepath.Join(envWorktreeDir, name)
			worktreeAbsPath := filepath.Join(opts.LabDir, worktreeRelPath)
			branch := igit.EnvBranchName(state.Name, envName, name)

			if err := os.MkdirAll(filepath.Dir(worktreeAbsPath), 0o755); err != nil {
				return fmt.Errorf("creating worktree parent dir: %w", err)
			}

			if err := igit.AddWorktree(opts.RepoPath, worktreeAbsPath, branch); err != nil {
				return fmt.Errorf("creating worktree for %s in env %s: %w", name, envName, err)
			}

			state.Repos = append(state.Repos, RepoState{
				Name:         name,
				Path:         opts.RepoPath,
				WorktreePath: worktreeRelPath,
				Branch:       branch,
				Environment:  envName,
			})
		}
	} else {
		// Single-environment mode.
		worktreeDir := state.WorktreeDir
		if worktreeDir == "" && len(state.Repos) > 0 {
			worktreeDir = filepath.Dir(state.Repos[0].WorktreePath)
		}
		if worktreeDir == "" {
			worktreeDir = "repos"
		}

		worktreeRelPath := filepath.Join(worktreeDir, name)
		worktreeAbsPath := filepath.Join(opts.LabDir, worktreeRelPath)
		branch := igit.BranchName(state.Name, name)

		if err := os.MkdirAll(filepath.Dir(worktreeAbsPath), 0o755); err != nil {
			return fmt.Errorf("creating worktree parent dir: %w", err)
		}

		if err := igit.AddWorktree(opts.RepoPath, worktreeAbsPath, branch); err != nil {
			return fmt.Errorf("creating worktree for %s: %w", name, err)
		}

		state.Repos = append(state.Repos, RepoState{
			Name:         name,
			Path:         opts.RepoPath,
			WorktreePath: worktreeRelPath,
			Branch:       branch,
		})
	}

	if err := WriteState(opts.LabDir, state); err != nil {
		return fmt.Errorf("writing lab state: %w", err)
	}

	hooks.Run(hooks.EventPostAddRepo, opts.LabDir)
	return nil
}

// inferEnvWorktreeDir finds the worktree directory for a given environment by
// looking at existing repos in that environment.
func inferEnvWorktreeDir(repos []RepoState, envName string) string {
	for _, r := range repos {
		if r.Environment == envName {
			return filepath.Dir(r.WorktreePath)
		}
	}
	// Fallback: use env name + repos (e.g. "env-a/repos").
	return filepath.Join(envName, "repos")
}

// RemoveRepoOptions holds parameters for removing repos from an existing lab.
type RemoveRepoOptions struct {
	LabDir    string
	RepoNames []string
	Force     bool
}

// RemoveRepo removes the named repos from a lab: tears down their worktrees and branches,
// then updates the state file.
func RemoveRepo(opts RemoveRepoOptions) error {
	state, err := ReadState(opts.LabDir)
	if err != nil {
		return fmt.Errorf("reading lab state: %w", err)
	}

	removing := make(map[string]bool, len(opts.RepoNames))
	for _, n := range opts.RepoNames {
		removing[n] = true
	}

	if !opts.Force {
		var targetRepos []RepoState
		for _, repo := range state.Repos {
			if removing[repo.Name] {
				targetRepos = append(targetRepos, repo)
			}
		}
		statuses, err := CheckTeardownSafety(opts.LabDir, targetRepos)
		if err != nil {
			return fmt.Errorf("safety check failed: %w", err)
		}
		var dirty []igit.WorktreeStatus
		for _, s := range statuses {
			if !s.IsClean() {
				dirty = append(dirty, s)
			}
		}
		if len(dirty) > 0 {
			return &ErrUnsafeWorktrees{Statuses: dirty}
		}
	}

	var remaining []RepoState
	var errs []error
	for _, repo := range state.Repos {
		if !removing[repo.Name] {
			remaining = append(remaining, repo)
			continue
		}
		worktreeAbsPath := filepath.Join(opts.LabDir, repo.WorktreePath)
		if err := igit.RemoveWorktree(repo.Path, worktreeAbsPath); err != nil {
			errs = append(errs, fmt.Errorf("removing worktree %s: %w", repo.Name, err))
		}
		if err := igit.DeleteBranch(repo.Path, repo.Branch); err != nil {
			errs = append(errs, fmt.Errorf("deleting branch %s: %w", repo.Branch, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("remove repo encountered errors: %w", errors.Join(errs...))
	}

	state.Repos = remaining
	if err := WriteState(opts.LabDir, state); err != nil {
		return fmt.Errorf("writing lab state: %w", err)
	}

	hooks.Run(hooks.EventPostRemoveRepo, opts.LabDir)
	return nil
}
