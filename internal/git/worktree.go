// Package git wraps git CLI commands for worktree lifecycle management.
// All operations shell out to the system git binary via exec.Command.
package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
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

// DefaultBranchFormat is used when no branch_format is configured.
const DefaultBranchFormat = "{{.LabName}}"

// branchVars are the variables available in branch format templates.
type branchVars struct {
	LabName  string
	RepoName string
	EnvName  string
	Date     string
	Custom   map[string]string
}

// FormatBranch executes format as a Go text/template with the given context variables
// and returns the resolved branch name. If envName is non-empty, it is appended as a
// /<envName> suffix. The result is validated as a legal git branch name.
func FormatBranch(format, labName, repoName, envName string, customVars map[string]string) (string, error) {
	if format == "" {
		format = DefaultBranchFormat
	}

	tmpl, err := template.New("branch").Parse(format)
	if err != nil {
		return "", fmt.Errorf("parsing branch format %q: %w", format, err)
	}

	vars := branchVars{
		LabName:  labName,
		RepoName: repoName,
		EnvName:  envName,
		Date:     "", // populated at lab creation time if needed
		Custom:   customVars,
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, vars); err != nil {
		return "", fmt.Errorf("executing branch format %q: %w", format, err)
	}

	branch := buf.String()
	if envName != "" {
		branch += "/" + envName
	}

	if err := ValidateBranchName(branch); err != nil {
		return "", err
	}

	return branch, nil
}

// ValidateBranchName checks that branch is a legal git branch name using
// git check-ref-format.
func ValidateBranchName(branch string) error {
	cmd := exec.Command("git", "check-ref-format", "--branch", branch)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("invalid branch name %q: %s", branch, strings.TrimSpace(string(out)))
	}
	return nil
}

