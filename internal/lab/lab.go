// Package lab implements the core lab lifecycle: creating labs from templates,
// listing existing labs, and tearing them down including worktree cleanup.
// Lab metadata is persisted to .repolab.yml in each lab directory.
package lab

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/bdunn313/repolab/internal/config"
	igit "github.com/bdunn313/repolab/internal/git"
	"github.com/bdunn313/repolab/internal/pathutil"
	itemplate "github.com/bdunn313/repolab/internal/template"
)

type worktreeRecord struct {
	repoPath, worktreePath, branch string
}

func rollbackWorktrees(records []worktreeRecord) {
	for i := len(records) - 1; i >= 0; i-- {
		w := records[i]
		if err := igit.RemoveWorktree(w.repoPath, w.worktreePath); err != nil {
			fmt.Fprintf(os.Stderr, "warning: rollback: removing worktree %s: %v\n", w.worktreePath, err)
		}
		if err := igit.DeleteBranch(w.repoPath, w.branch); err != nil {
			fmt.Fprintf(os.Stderr, "warning: rollback: deleting branch %s: %v\n", w.branch, err)
		}
	}
}

// CreateOptions holds everything needed to create a lab.
type CreateOptions struct {
	Name         string
	LabsDir      string
	Template     *itemplate.Template
	RepoPaths    []string // absolute paths to repos
	CustomVars   map[string]string
	BranchFormat string // Go template for branch names; empty = default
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
	var created []worktreeRecord

	cleanupAll := func() {
		rollbackWorktrees(created)
		_ = os.RemoveAll(labDir)
	}

	// Resolve branch format: explicit option > default.
	branchFormat := opts.BranchFormat

	// Create worktrees and build repo state — two modes: single-env and multi-env (A/B).
	var repoStates []RepoState

	if len(opts.Template.Meta.Environments) > 0 {
		// Multi-environment mode: create one worktree per repo per environment.
		for _, env := range opts.Template.Meta.Environments {
			for _, repoPath := range opts.RepoPaths {
				name := igit.RepoName(repoPath)
				worktreeRelPath := filepath.Clean(filepath.Join(env.WorktreeDir, name))
				worktreeAbsPath, err := pathutil.SafeJoin(labDir, worktreeRelPath)
				if err != nil {
					cleanupAll()
					return "", fmt.Errorf("invalid worktree path for %s in env %s: %w", name, env.Name, err)
				}
				branch, err := igit.FormatBranch(branchFormat, opts.Name, name, env.Name, opts.CustomVars)
				if err != nil {
					cleanupAll()
					return "", fmt.Errorf("formatting branch for %s in env %s: %w", name, env.Name, err)
				}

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
		}
	} else {
		// Single-environment mode: one worktree per repo under WorktreeDir.
		for _, repoPath := range opts.RepoPaths {
			name := igit.RepoName(repoPath)
			worktreeRelPath := filepath.Clean(filepath.Join(opts.Template.Meta.WorktreeDir, name))
			worktreeAbsPath, err := pathutil.SafeJoin(labDir, worktreeRelPath)
			if err != nil {
				cleanupAll()
				return "", fmt.Errorf("invalid worktree path for %s: %w", name, err)
			}
			branch, err := igit.FormatBranch(branchFormat, opts.Name, name, "", opts.CustomVars)
			if err != nil {
				cleanupAll()
				return "", fmt.Errorf("formatting branch for %s: %w", name, err)
			}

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

	// Render template into lab dir using the same var-building logic as preview.
	vars := BuildVars(opts.Name, opts.RepoPaths, opts.Template, branchFormat, opts.CustomVars)
	vars.Custom = opts.CustomVars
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
		BranchFormat: branchFormat,
		WorktreeDir:  opts.Template.Meta.WorktreeDir,
		Environments: envNames,
		CustomVars:   opts.CustomVars,
		Repos:        repoStates,
	}
	if err := WriteState(labDir, state); err != nil {
		cleanupAll()
		return "", fmt.Errorf("writing lab state: %w", err)
	}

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

// ErrRemoveRepoIncomplete is returned when RemoveRepo partially succeeds but
// one or more target repos fail to be fully removed. Successful removals are
// persisted to state incrementally.
type ErrRemoveRepoIncomplete struct {
	Errs []error
}

func (e *ErrRemoveRepoIncomplete) Error() string {
	return fmt.Sprintf("remove-repo incomplete; state persisted for successful removals: %s", errors.Join(e.Errs...))
}

func (e *ErrRemoveRepoIncomplete) Unwrap() []error {
	return e.Errs
}

// CheckTeardownSafety inspects each repo's worktree for uncommitted work,
// unpublished branches, unmerged commits, and out-of-date state.
// It returns one WorktreeStatus per repo; callers can test IsClean() on each.
func CheckTeardownSafety(labDir string, repos []RepoState) ([]igit.WorktreeStatus, error) {
	var statuses []igit.WorktreeStatus
	for _, repo := range repos {
		worktreeAbsPath, err := pathutil.SafeJoin(labDir, repo.WorktreePath)
		if err != nil {
			return nil, fmt.Errorf("invalid worktree path for %s: %w", repo.Name, err)
		}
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

	worktreeAbsPaths := make([]string, len(state.Repos))
	for i, repo := range state.Repos {
		worktreeAbsPath, err := pathutil.SafeJoin(labDir, repo.WorktreePath)
		if err != nil {
			return fmt.Errorf("invalid worktree path for %s: %w", repo.Name, err)
		}
		worktreeAbsPaths[i] = worktreeAbsPath
	}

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
	for i, repo := range state.Repos {
		worktreeAbsPath := worktreeAbsPaths[i]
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

	type addMutation struct {
		repoState       RepoState
		worktreeAbsPath string
	}
	var mutations []addMutation

	if len(state.Environments) > 0 {
		// Multi-environment mode: one worktree per environment.
		for _, envName := range state.Environments {
			envWorktreeDir := inferEnvWorktreeDir(state.Repos, envName)
			worktreeRelPath := filepath.Clean(filepath.Join(envWorktreeDir, name))
			worktreeAbsPath, err := pathutil.SafeJoin(opts.LabDir, worktreeRelPath)
			if err != nil {
				return fmt.Errorf("invalid worktree path for %s in env %s: %w", name, envName, err)
			}
			branch, err := igit.FormatBranch(state.BranchFormat, state.Name, name, envName, state.CustomVars)
			if err != nil {
				return fmt.Errorf("formatting branch for %s in env %s: %w", name, envName, err)
			}
			mutations = append(mutations, addMutation{
				repoState: RepoState{
					Name:         name,
					Path:         opts.RepoPath,
					WorktreePath: worktreeRelPath,
					Branch:       branch,
					Environment:  envName,
				},
				worktreeAbsPath: worktreeAbsPath,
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

		worktreeRelPath := filepath.Clean(filepath.Join(worktreeDir, name))
		worktreeAbsPath, err := pathutil.SafeJoin(opts.LabDir, worktreeRelPath)
		if err != nil {
			return fmt.Errorf("invalid worktree path for %s: %w", name, err)
		}
		branch, err := igit.FormatBranch(state.BranchFormat, state.Name, name, "", state.CustomVars)
		if err != nil {
			return fmt.Errorf("formatting branch for %s: %w", name, err)
		}
		mutations = append(mutations, addMutation{
			repoState: RepoState{
				Name:         name,
				Path:         opts.RepoPath,
				WorktreePath: worktreeRelPath,
				Branch:       branch,
			},
			worktreeAbsPath: worktreeAbsPath,
		})
	}

	var created []worktreeRecord
	rollback := func() {
		rollbackWorktrees(created)
	}

	for _, mutation := range mutations {
		if err := os.MkdirAll(filepath.Dir(mutation.worktreeAbsPath), 0o755); err != nil {
			rollback()
			return fmt.Errorf("creating worktree parent dir: %w", err)
		}

		if err := igit.AddWorktree(opts.RepoPath, mutation.worktreeAbsPath, mutation.repoState.Branch); err != nil {
			rollback()
			if mutation.repoState.Environment != "" {
				return fmt.Errorf("creating worktree for %s in env %s: %w", name, mutation.repoState.Environment, err)
			}
			return fmt.Errorf("creating worktree for %s: %w", name, err)
		}
		created = append(created, worktreeRecord{
			repoPath:     opts.RepoPath,
			worktreePath: mutation.worktreeAbsPath,
			branch:       mutation.repoState.Branch,
		})
	}

	for _, mutation := range mutations {
		state.Repos = append(state.Repos, mutation.repoState)
	}

	if err := WriteState(opts.LabDir, state); err != nil {
		rollback()
		return fmt.Errorf("writing lab state: %w", err)
	}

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

	var targetRepos []RepoState
	targetPaths := make([]string, 0, len(state.Repos))
	for _, repo := range state.Repos {
		if !removing[repo.Name] {
			continue
		}
		worktreeAbsPath, err := pathutil.SafeJoin(opts.LabDir, repo.WorktreePath)
		if err != nil {
			return fmt.Errorf("invalid worktree path for %s: %w", repo.Name, err)
		}
		targetRepos = append(targetRepos, repo)
		targetPaths = append(targetPaths, worktreeAbsPath)
	}

	if !opts.Force {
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

	var errs []error
	for i, repo := range targetRepos {
		worktreeAbsPath := targetPaths[i]
		if err := igit.RemoveWorktree(repo.Path, worktreeAbsPath); err != nil {
			errs = append(errs, fmt.Errorf("removing worktree %s: %w", repo.Name, err))
			continue
		}

		if err := igit.DeleteBranch(repo.Path, repo.Branch); err != nil {
			errs = append(errs, fmt.Errorf("deleting branch %s (worktree already removed): %w", repo.Branch, err))
		}

		var removed bool
		state.Repos, removed = removeRepoStateEntry(state.Repos, repo)
		if !removed {
			errs = append(errs, fmt.Errorf("internal state drift removing %s", repo.Name))
			continue
		}
		if err := WriteState(opts.LabDir, state); err != nil {
			errs = append(errs, fmt.Errorf("persisting state after removing %s: %w", repo.Name, err))
			return &ErrRemoveRepoIncomplete{Errs: errs}
		}
	}

	if len(errs) > 0 {
		return &ErrRemoveRepoIncomplete{Errs: errs}
	}
	return nil
}

func removeRepoStateEntry(repos []RepoState, target RepoState) ([]RepoState, bool) {
	for i, repo := range repos {
		if repo == target {
			return append(repos[:i], repos[i+1:]...), true
		}
	}
	return repos, false
}
