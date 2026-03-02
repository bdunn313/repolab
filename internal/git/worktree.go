// Package git wraps git CLI commands for worktree lifecycle management.
// All operations shell out to the system git binary via exec.Command.
package git

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var validLabName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

// ValidateLabName returns an error if name is not a valid lab name.
// Valid names start with a letter or digit and contain only letters, digits,
// hyphens, underscores, and dots. Double dots and the ".lock" suffix are also
// rejected because git forbids them in branch name components.
func ValidateLabName(name string) error {
	if name == "" {
		return fmt.Errorf("lab name cannot be empty")
	}
	if !validLabName.MatchString(name) {
		return fmt.Errorf("lab name %q contains invalid characters; use letters, digits, hyphens, underscores, and dots only", name)
	}
	if strings.Contains(name, "..") {
		return fmt.Errorf("lab name %q contains '..', which is not allowed", name)
	}
	if strings.HasSuffix(name, ".lock") {
		return fmt.Errorf("lab name %q cannot end in '.lock'", name)
	}
	return nil
}

// IsRepo reports whether path is the root of a git repository.
// It handles both regular repos (.git directory) and git worktrees (.git file).
func IsRepo(path string) bool {
	cmd := exec.Command("git", "-C", path, "rev-parse", "--git-dir")
	return cmd.Run() == nil
}

// RepoName returns the base name of the repo from its path.
func RepoName(repoPath string) string {
	base := filepath.Base(repoPath)
	// Strip common .git suffix if bare repo
	return strings.TrimSuffix(base, ".git")
}

// AddWorktree creates a new worktree with a new branch at the given path.
// repoPath: absolute path to the source repo
// worktreePath: absolute path where the worktree should be created
// branch: name of the new branch to create
func AddWorktree(repoPath, worktreePath, branch string) error {
	cmd := exec.Command("git", "-C", repoPath, "worktree", "add", "-b", branch, worktreePath, "HEAD")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git worktree add failed: %w\n%s", err, string(out))
	}
	return nil
}

// RemoveWorktree removes an existing worktree (force removes it).
// repoPath: absolute path to the source repo
// worktreePath: absolute path of the worktree to remove
func RemoveWorktree(repoPath, worktreePath string) error {
	cmd := exec.Command("git", "-C", repoPath, "worktree", "remove", "--force", worktreePath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git worktree remove failed: %w\n%s", err, string(out))
	}
	return nil
}

// DeleteBranch deletes a local branch in the given repo.
func DeleteBranch(repoPath, branch string) error {
	cmd := exec.Command("git", "-C", repoPath, "branch", "-D", branch)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git branch -D failed: %w\n%s", err, string(out))
	}
	return nil
}

// BranchName returns the standardized branch name for a lab/repo pair.
func BranchName(labName, repoName string) string {
	return fmt.Sprintf("repolab/%s/%s", labName, repoName)
}

// EnvBranchName returns the standardized branch name for a lab/environment/repo combination.
// Used by multi-environment (A/B) templates where each environment gets its own branch.
func EnvBranchName(labName, envName, repoName string) string {
	return fmt.Sprintf("repolab/%s/%s/%s", labName, envName, repoName)
}
