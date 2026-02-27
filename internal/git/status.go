package git

import (
	"fmt"
	"os/exec"
	"strings"
)

// WorktreeStatus summarises potential data-loss conditions for one worktree.
type WorktreeStatus struct {
	RepoName         string
	UncommittedFiles bool
	NoUpstream       bool
	UnmergedCommits  []string // one-line git log entries
	OutOfDateCommits []string // one-line git log entries
}

// IsClean returns true when no warnings apply.
func (w WorktreeStatus) IsClean() bool {
	return !w.UncommittedFiles && !w.NoUpstream &&
		len(w.UnmergedCommits) == 0 && len(w.OutOfDateCommits) == 0
}

// HasUncommittedChanges reports whether the worktree has staged or unstaged changes.
func HasUncommittedChanges(worktreePath string) (bool, error) {
	cmd := exec.Command("git", "-C", worktreePath, "status", "--porcelain")
	out, err := cmd.Output()
	if err != nil {
		return false, fmt.Errorf("git status failed in %s: %w", worktreePath, err)
	}
	return parsePortelain(string(out)), nil
}

// HasUpstream reports whether branch has a remote tracking ref configured.
func HasUpstream(repoPath, branch string) (bool, error) {
	cmd := exec.Command("git", "-C", repoPath, "rev-parse", "--abbrev-ref",
		branch+"@{upstream}")
	err := cmd.Run()
	if err != nil {
		// exit 128 = no upstream configured; not an error condition
		return false, nil
	}
	return true, nil
}

// DefaultRemoteBranch returns the default remote branch (e.g. origin/main),
// falling back to "origin/main" if it cannot be determined.
func DefaultRemoteBranch(repoPath string) string {
	cmd := exec.Command("git", "-C", repoPath, "symbolic-ref",
		"--short", "refs/remotes/origin/HEAD")
	out, err := cmd.Output()
	if err != nil {
		return "origin/main"
	}
	return strings.TrimSpace(string(out))
}

// UnmergedCommits returns one-line summaries of commits on branch not reachable
// from baseBranch. An empty slice means the branch is fully merged.
func UnmergedCommits(repoPath, branch, baseBranch string) ([]string, error) {
	cmd := exec.Command("git", "-C", repoPath, "log", "--oneline",
		baseBranch+".."+branch)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}
	return parseCommitLines(string(out)), nil
}

// OutOfDateCommits returns commits present in the upstream that are not in branch
// (i.e. the branch is behind). Returns nil if no upstream is configured.
func OutOfDateCommits(repoPath, branch string) ([]string, error) {
	hasUp, err := HasUpstream(repoPath, branch)
	if err != nil || !hasUp {
		return nil, err
	}
	cmd := exec.Command("git", "-C", repoPath, "log", "--oneline",
		branch+".."+branch+"@{upstream}")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %w", err)
	}
	return parseCommitLines(string(out)), nil
}

// CheckWorktree runs all safety checks for a single worktree and returns its status.
// worktreePath is the absolute path to the checked-out worktree directory.
// repoPath is the source repository root.
// branch is the lab branch name.
func CheckWorktree(repoPath, worktreePath, branch string) (WorktreeStatus, error) {
	s := WorktreeStatus{RepoName: RepoName(repoPath)}

	var err error
	s.UncommittedFiles, err = HasUncommittedChanges(worktreePath)
	if err != nil {
		return s, err
	}

	hasUp, err := HasUpstream(repoPath, branch)
	if err != nil {
		return s, err
	}
	s.NoUpstream = !hasUp

	base := DefaultRemoteBranch(repoPath)
	s.UnmergedCommits, err = UnmergedCommits(repoPath, branch, base)
	if err != nil {
		return s, err
	}

	s.OutOfDateCommits, err = OutOfDateCommits(repoPath, branch)
	if err != nil {
		return s, err
	}

	return s, nil
}

// parsePortelain returns true when output from git status --porcelain is non-empty.
func parsePortelain(out string) bool {
	return len(strings.TrimSpace(out)) > 0
}

// parseCommitLines splits git log --oneline output into individual commit lines.
// Returns nil for empty output.
func parseCommitLines(out string) []string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return nil
	}
	return lines
}
