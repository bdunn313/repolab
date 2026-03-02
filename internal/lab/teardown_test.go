package lab

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	igit "github.com/bdunn313/repolab/internal/git"
)

// initGitRepoWithBareRemote creates a git repo wired to a local bare repo as
// "origin". The initial commit is pushed so refs/remotes/origin/main exists.
func initGitRepoWithBareRemote(t *testing.T) string {
	t.Helper()
	bareDir := t.TempDir()
	mustGit(t, bareDir, "init", "--bare")

	repoDir := t.TempDir()
	mustGit(t, repoDir, "init")
	mustGit(t, repoDir, "config", "user.email", "test@repolab.test")
	mustGit(t, repoDir, "config", "user.name", "Test")
	mustGit(t, repoDir, "remote", "add", "origin", bareDir)
	mustGit(t, repoDir, "commit", "--allow-empty", "-m", "init")
	mustGit(t, repoDir, "push", "-u", "origin", "HEAD:main")
	mustGit(t, repoDir, "fetch", "origin")
	return repoDir
}

// TestTeardown_PreservesStateOnWorktreeError verifies that when RemoveWorktree
// fails and Force is false, Teardown returns ErrTeardownIncomplete and the lab
// state file is preserved so the user can retry.
func TestTeardown_PreservesStateOnWorktreeError(t *testing.T) {
	labsDir := t.TempDir()
	repoDir := initGitRepoWithBareRemote(t)

	// Create a real lab so CheckTeardownSafety has a valid worktree to inspect.
	labDir, err := Create(CreateOptions{
		Name:      "preserve-test",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repoDir},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Push the lab branch to give it an upstream so safety check considers it clean.
	state, err := ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	branch := state.Repos[0].Branch
	mustGit(t, repoDir, "push", "-u", "origin", branch)
	mustGit(t, repoDir, "fetch", "origin")

	// Make .git/worktrees unwritable so git worktree remove fails.
	// Deferred restore ensures temp-dir cleanup succeeds after the test.
	worktreesMetaDir := filepath.Join(repoDir, ".git", "worktrees")
	if err := os.Chmod(worktreesMetaDir, 0o555); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	defer os.Chmod(worktreesMetaDir, 0o755) //nolint:errcheck

	err = Teardown(TeardownOptions{
		Name:    "preserve-test",
		LabsDir: labsDir,
		Force:   false,
	})
	if err == nil {
		t.Fatal("expected Teardown to return an error")
	}

	// Error must be ErrTeardownIncomplete, not a safety-check error.
	var incomplete *ErrTeardownIncomplete
	if !errors.As(err, &incomplete) {
		t.Errorf("expected *ErrTeardownIncomplete, got %T: %v", err, err)
	}

	// State file must still exist so the user can inspect and retry.
	stateFile := filepath.Join(labDir, stateFileName)
	if _, statErr := os.Stat(stateFile); statErr != nil {
		t.Errorf("state file should be preserved after ErrTeardownIncomplete, but: %v", statErr)
	}
}

// TestTeardown_Force_RemovesLabDir verifies that when Force is true, Teardown
// removes the lab directory even when RemoveWorktree fails, so users have an
// escape hatch for permanently inaccessible worktrees.
func TestTeardown_Force_RemovesLabDir(t *testing.T) {
	labsDir := t.TempDir()
	repoDir := initGitRepo(t) // no remote needed — Force skips safety check
	repoName := igit.RepoName(repoDir)

	// Write a state file that references a worktree that was never created.
	// RemoveWorktree will fail because the path is not a registered worktree.
	labDir := filepath.Join(labsDir, "force-test")
	if err := os.MkdirAll(labDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	state := &State{
		Name:      "force-test",
		Template:  "test",
		CreatedAt: time.Now(),
		Repos: []RepoState{{
			Name:         repoName,
			Path:         repoDir,
			WorktreePath: filepath.Join("repos", repoName),
			Branch:       igit.BranchName("force-test", repoName),
		}},
	}
	if err := WriteState(labDir, state); err != nil {
		t.Fatalf("WriteState: %v", err)
	}

	err := Teardown(TeardownOptions{
		Name:    "force-test",
		LabsDir: labsDir,
		Force:   true,
	})

	// Teardown should return an error (RemoveWorktree failed) but still
	// remove the lab directory.
	if err == nil {
		t.Fatal("expected Teardown to return an error for missing worktree")
	}

	// Lab directory must be gone even though RemoveWorktree failed.
	if _, statErr := os.Stat(labDir); !os.IsNotExist(statErr) {
		t.Errorf("lab directory should be removed with --force, but still exists: %v", statErr)
	}
}
