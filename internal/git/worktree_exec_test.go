package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// initRepo creates a git repo at a temp dir with one empty commit.
// Branch is pinned to "main" via -b so tests don't depend on the
// environment's init.defaultBranch (see SPEC.md §B2).
func initRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-b", "main")
	runGit(t, dir, "config", "user.email", "test@repolab.test")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "commit", "--allow-empty", "-m", "init")
	return dir
}

// initRepoWithRemote creates a git repo wired to a local bare repo as "origin",
// pushes HEAD:main so refs/remotes/origin/main exists.
func initRepoWithRemote(t *testing.T) string {
	t.Helper()
	bareDir := t.TempDir()
	runGit(t, bareDir, "init", "--bare")
	repoDir := t.TempDir()
	runGit(t, repoDir, "init", "-b", "main")
	runGit(t, repoDir, "config", "user.email", "test@repolab.test")
	runGit(t, repoDir, "config", "user.name", "Test")
	runGit(t, repoDir, "remote", "add", "origin", bareDir)
	runGit(t, repoDir, "commit", "--allow-empty", "-m", "init")
	runGit(t, repoDir, "push", "-u", "origin", "HEAD:main")
	runGit(t, repoDir, "remote", "set-head", "origin", "main")
	runGit(t, repoDir, "fetch", "origin")
	return repoDir
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
}

func TestAddRemoveWorktree_Lifecycle(t *testing.T) {
	repo := initRepo(t)
	wt := filepath.Join(t.TempDir(), "wt")
	branch := "testlab"

	if err := AddWorktree(repo, wt, branch); err != nil {
		t.Fatalf("AddWorktree: %v", err)
	}
	if _, err := os.Stat(wt); err != nil {
		t.Fatalf("worktree dir missing: %v", err)
	}
	if !IsRepo(wt) {
		t.Error("AddWorktree: path is not a git repo")
	}

	if err := RemoveWorktree(repo, wt); err != nil {
		t.Fatalf("RemoveWorktree: %v", err)
	}
	if _, err := os.Stat(wt); !os.IsNotExist(err) {
		t.Errorf("worktree dir should be gone, stat err: %v", err)
	}

	if err := DeleteBranch(repo, branch); err != nil {
		t.Fatalf("DeleteBranch: %v", err)
	}
}

func TestAddWorktree_FailsOnNonRepo(t *testing.T) {
	notRepo := t.TempDir()
	wt := filepath.Join(t.TempDir(), "wt")
	err := AddWorktree(notRepo, wt, "b")
	if err == nil {
		t.Fatal("expected error for non-repo source")
	}
	if !strings.Contains(err.Error(), "git worktree add failed") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRemoveWorktree_FailsOnMissingPath(t *testing.T) {
	repo := initRepo(t)
	err := RemoveWorktree(repo, filepath.Join(t.TempDir(), "nope"))
	if err == nil {
		t.Fatal("expected error removing unregistered worktree")
	}
}

func TestDeleteBranch_FailsOnMissingBranch(t *testing.T) {
	repo := initRepo(t)
	err := DeleteBranch(repo, "no-such-branch")
	if err == nil {
		t.Fatal("expected error deleting nonexistent branch")
	}
}

func TestValidateBranchName_Invalid(t *testing.T) {
	cases := []string{
		"", "  ", "-bad", "bad..name", "has space", "bad.lock",
	}
	for _, name := range cases {
		if err := ValidateBranchName(name); err == nil {
			t.Errorf("ValidateBranchName(%q) = nil, want error", name)
		}
	}
}

func TestValidateBranchName_Valid(t *testing.T) {
	cases := []string{
		"feat/foo", "my-lab", "lab/env-a", "a_b.c",
	}
	for _, name := range cases {
		if err := ValidateBranchName(name); err != nil {
			t.Errorf("ValidateBranchName(%q) = %v, want nil", name, err)
		}
	}
}
