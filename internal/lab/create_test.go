package lab

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	itemplate "github.com/bdunn313/repolab/internal/template"
)

// initGitRepo creates a new git repo in a temp subdirectory with one empty commit.
// Returns the repo's absolute path.
func initGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	mustGit(t, dir, "init")
	mustGit(t, dir, "config", "user.email", "test@repolab.test")
	mustGit(t, dir, "config", "user.name", "Test")
	mustGit(t, dir, "commit", "--allow-empty", "-m", "init")
	return dir
}

// mustGit runs a git command in dir and fails the test on error.
func mustGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
}

// worktreeCount returns the number of worktree entries for repoDir.
// The main worktree (the repo itself) always counts as 1.
func worktreeCount(t *testing.T, repoDir string) int {
	t.Helper()
	cmd := exec.Command("git", "-C", repoDir, "worktree", "list")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git worktree list in %s: %v", repoDir, err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	count := 0
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			count++
		}
	}
	return count
}

// worktreeListOutput returns the raw output of git worktree list for repoDir.
func worktreeListOutput(t *testing.T, repoDir string) string {
	t.Helper()
	cmd := exec.Command("git", "-C", repoDir, "worktree", "list")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git worktree list in %s: %v", repoDir, err)
	}
	return string(out)
}

// minimalTemplate returns a template with no files (only meta) for use in tests.
func minimalTemplate() *itemplate.Template {
	return &itemplate.Template{
		Meta: itemplate.Meta{
			Name:        "test",
			WorktreeDir: "repos",
		},
		FS: fstest.MapFS{},
	}
}

// multiEnvTemplate returns a template with two environments (a, b) for use in tests.
func multiEnvTemplate() *itemplate.Template {
	return &itemplate.Template{
		Meta: itemplate.Meta{
			Name: "test-ab",
			Environments: []itemplate.EnvSpec{
				{Name: "a", WorktreeDir: "env-a/repos"},
				{Name: "b", WorktreeDir: "env-b/repos"},
			},
		},
		FS: fstest.MapFS{},
	}
}

// TestCreate_SingleEnv_WritesStateAndWorktrees verifies that Create produces a valid
// state file and registers worktrees in each source repo.
func TestCreate_SingleEnv_WritesStateAndWorktrees(t *testing.T) {
	labsDir := t.TempDir()
	repo1 := initGitRepo(t)
	repo2 := initGitRepo(t)

	labDir, err := Create(CreateOptions{
		Name:      "test-lab",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repo1, repo2},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// State file must exist and round-trip correctly.
	state, err := ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	if state.Name != "test-lab" {
		t.Errorf("state.Name: got %q, want %q", state.Name, "test-lab")
	}
	if len(state.Repos) != 2 {
		t.Fatalf("state.Repos: got %d entries, want 2", len(state.Repos))
	}

	// Each repo entry must use the BranchName pattern and have a WorktreePath.
	for _, rs := range state.Repos {
		wantBranch := "repolab/test-lab/" + rs.Name
		if rs.Branch != wantBranch {
			t.Errorf("repo %s branch: got %q, want %q", rs.Name, rs.Branch, wantBranch)
		}
		if rs.WorktreePath == "" {
			t.Errorf("repo %s has empty WorktreePath", rs.Name)
		}
		// Worktree path must exist on disk.
		worktreeAbs := filepath.Join(labDir, rs.WorktreePath)
		if _, err := os.Stat(worktreeAbs); err != nil {
			t.Errorf("worktree path %s: %v", worktreeAbs, err)
		}
	}

	// Each source repo must show 2 worktree entries: HEAD + the new one.
	for _, repoPath := range []string{repo1, repo2} {
		if n := worktreeCount(t, repoPath); n != 2 {
			t.Errorf("git worktree list for %s: want 2 entries, got %d\n%s",
				repoPath, n, worktreeListOutput(t, repoPath))
		}
	}
}

// TestCreate_RollsBackWorktreesOnFailure verifies that when AddWorktree fails for repo N,
// all previously created worktrees (repos 1..N-1) are removed so no dangling entries remain.
func TestCreate_RollsBackWorktreesOnFailure(t *testing.T) {
	labsDir := t.TempDir()
	repo1 := initGitRepo(t)
	notARepo := t.TempDir() // not a git repo — AddWorktree will fail

	_, err := Create(CreateOptions{
		Name:      "rollback-test",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repo1, notARepo},
	})
	if err == nil {
		t.Fatal("expected Create to return an error for non-git repo")
	}

	// Lab directory must not exist after the failed create.
	labDir := filepath.Join(labsDir, "rollback-test")
	if _, statErr := os.Stat(labDir); !os.IsNotExist(statErr) {
		t.Errorf("lab directory %s should not exist after failed create", labDir)
	}

	// repo1 must have exactly 1 worktree entry (the HEAD worktree only — no dangling entries).
	if n := worktreeCount(t, repo1); n != 1 {
		t.Errorf("git worktree list for repo1: want 1 entry (HEAD only), got %d\n%s",
			n, worktreeListOutput(t, repo1))
	}
}
