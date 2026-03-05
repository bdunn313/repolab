package lab

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// makeRepoWithRemote creates a local git repo backed by a bare remote.
// origin/main is pushed so safety-check git commands (git log origin/main..)
// run without error. Returns the local repo path.
func makeRepoWithRemote(t *testing.T, name string) string {
	t.Helper()
	base := t.TempDir()
	bare := filepath.Join(base, name+".git")
	local := filepath.Join(base, name)
	for _, d := range []string{bare, local} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}
	mustGit(t, bare, "init", "--bare")
	mustGit(t, local, "init")
	mustGit(t, local, "config", "user.email", "test@repolab.test")
	mustGit(t, local, "config", "user.name", "Test")
	mustGit(t, local, "remote", "add", "origin", bare)
	mustGit(t, local, "commit", "--allow-empty", "-m", "initial")
	mustGit(t, local, "push", "-u", "origin", "HEAD:main")
	return local
}

// TestTeardown_CleanLab_RemovesEverything verifies that tearing down a clean lab
// (branch pushed to origin, no uncommitted changes) removes the lab directory
// and all worktrees, and leaves the source repo's main worktree intact.
func TestTeardown_CleanLab_RemovesEverything(t *testing.T) {
	repo := makeRepoWithRemote(t, "my-repo")
	labsDir := t.TempDir()

	labDir, err := Create(CreateOptions{
		Name:      "tear-lab",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repo},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	state, _ := ReadState(labDir)
	branch := state.Repos[0].Branch

	// Push the lab branch so it has an upstream — otherwise the safety check
	// flags it as NoUpstream and blocks teardown without --force.
	mustGit(t, repo, "push", "-u", "origin", branch)

	err = Teardown(TeardownOptions{
		Name:    "tear-lab",
		LabsDir: labsDir,
		Force:   false,
	})
	if err != nil {
		t.Fatalf("Teardown: %v", err)
	}

	// Lab directory must be gone.
	if _, err := os.Stat(labDir); err == nil {
		t.Error("lab directory should not exist after Teardown")
	}

	// Source repo should have only its main worktree.
	if count := worktreeCount(t, repo); count != 1 {
		t.Errorf("expected 1 worktree after Teardown, got %d\n%s",
			count, worktreeListOutput(t, repo))
	}
}

// TestTeardown_DirtyWorktree_ReturnsErrUnsafe verifies that Teardown (without --force)
// returns *ErrUnsafeWorktrees when the worktree has uncommitted files and preserves
// the lab directory so the user can inspect and retry.
func TestTeardown_DirtyWorktree_ReturnsErrUnsafe(t *testing.T) {
	// Use a repo with a remote so the safety-check git log commands run without error.
	repo := makeRepoWithRemote(t, "my-repo")
	labsDir := t.TempDir()

	labDir, err := Create(CreateOptions{
		Name:      "dirty-lab",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repo},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	state, _ := ReadState(labDir)
	branch := state.Repos[0].Branch

	// Push the branch so NoUpstream doesn't obscure the dirty-file check.
	mustGit(t, repo, "push", "-u", "origin", branch)

	// Write an uncommitted file to the worktree.
	worktreeAbs := filepath.Join(labDir, state.Repos[0].WorktreePath)
	if err := os.WriteFile(filepath.Join(worktreeAbs, "uncommitted.txt"), []byte("dirty"), 0o644); err != nil {
		t.Fatalf("writing dirty file: %v", err)
	}

	err = Teardown(TeardownOptions{
		Name:    "dirty-lab",
		LabsDir: labsDir,
		Force:   false,
	})
	var unsafeErr *ErrUnsafeWorktrees
	if !errors.As(err, &unsafeErr) {
		t.Fatalf("expected *ErrUnsafeWorktrees, got: %v (%T)", err, err)
	}
	if len(unsafeErr.Statuses) == 0 {
		t.Error("ErrUnsafeWorktrees.Statuses should not be empty")
	}

	// Lab directory must still exist (state preserved for retry).
	if _, err := os.Stat(labDir); err != nil {
		t.Errorf("lab directory should still exist after blocked Teardown: %v", err)
	}
}

// TestTeardown_Force_RemovesDespiteDirty verifies that --force tears down a lab
// even when the worktree contains uncommitted changes.
func TestTeardown_Force_RemovesDespiteDirty(t *testing.T) {
	repo := initGitRepo(t)
	labsDir := t.TempDir()

	labDir, err := Create(CreateOptions{
		Name:      "force-lab",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repo},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Write an uncommitted file to the worktree.
	state, _ := ReadState(labDir)
	worktreeAbs := filepath.Join(labDir, state.Repos[0].WorktreePath)
	if err := os.WriteFile(filepath.Join(worktreeAbs, "uncommitted.txt"), []byte("dirty"), 0o644); err != nil {
		t.Fatalf("writing dirty file: %v", err)
	}

	err = Teardown(TeardownOptions{
		Name:    "force-lab",
		LabsDir: labsDir,
		Force:   true,
	})
	if err != nil {
		t.Fatalf("Teardown with Force: %v", err)
	}

	// Lab directory must be gone.
	if _, err := os.Stat(labDir); err == nil {
		t.Error("lab directory should not exist after forced Teardown")
	}
}

// TestAddRepo_SingleEnv_AppendsRepo verifies that AddRepo appends a new repo to
// state with the correct branch and worktree path and creates the worktree on disk.
func TestAddRepo_SingleEnv_AppendsRepo(t *testing.T) {
	repoA := initGitRepo(t)
	repoB := initGitRepo(t)
	labsDir := t.TempDir()

	labDir, err := Create(CreateOptions{
		Name:      "add-lab",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repoA},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := AddRepo(AddRepoOptions{
		LabDir:   labDir,
		RepoPath: repoB,
	}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}

	state, err := ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	if len(state.Repos) != 2 {
		t.Fatalf("expected 2 repos after AddRepo, got %d", len(state.Repos))
	}

	// Find the newly added repo by matching the source path.
	var added *RepoState
	for i := range state.Repos {
		if state.Repos[i].Path == repoB {
			added = &state.Repos[i]
			break
		}
	}
	if added == nil {
		t.Fatalf("repoB (path %s) not found in state after AddRepo", repoB)
	}

	wantBranch := "repolab/add-lab/" + added.Name
	if added.Branch != wantBranch {
		t.Errorf("added repo Branch: got %q, want %q", added.Branch, wantBranch)
	}

	// WorktreePath should be under the same worktree dir as the existing repos.
	if !strings.HasPrefix(added.WorktreePath, "repos/") {
		t.Errorf("added repo WorktreePath: got %q, expected prefix repos/", added.WorktreePath)
	}

	// Worktree directory must exist on disk.
	worktreeAbs := filepath.Join(labDir, added.WorktreePath)
	if _, err := os.Stat(worktreeAbs); err != nil {
		t.Errorf("worktree for added repo should exist: %v", err)
	}

	// Source repo should have 2 worktree entries (main + new).
	if count := worktreeCount(t, repoB); count != 2 {
		t.Errorf("expected 2 worktrees in repoB after AddRepo, got %d", count)
	}
}

// TestAddRepo_MultiEnv_CreatesWorktreePerEnv verifies that AddRepo creates one worktree
// per environment with correct branch names and environment fields when the lab has
// Environments set in state.
func TestAddRepo_MultiEnv_CreatesWorktreePerEnv(t *testing.T) {
	repoA := initGitRepo(t)
	repoB := initGitRepo(t)
	labsDir := t.TempDir()

	labDir, err := Create(CreateOptions{
		Name:      "ab-add",
		LabsDir:   labsDir,
		Template:  multiEnvTemplate(),
		RepoPaths: []string{repoA},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Verify initial state has environments and 2 repo entries (1 repo × 2 envs).
	state, err := ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	if len(state.Environments) != 2 {
		t.Fatalf("expected 2 environments, got %d", len(state.Environments))
	}
	if len(state.Repos) != 2 {
		t.Fatalf("expected 2 repo entries (1 repo × 2 envs), got %d", len(state.Repos))
	}

	// Add a second repo.
	if err := AddRepo(AddRepoOptions{
		LabDir:   labDir,
		RepoPath: repoB,
	}); err != nil {
		t.Fatalf("AddRepo: %v", err)
	}

	state, err = ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState after AddRepo: %v", err)
	}

	// Should now have 4 entries: 2 repos × 2 envs.
	if len(state.Repos) != 4 {
		t.Fatalf("expected 4 repo entries (2 repos × 2 envs), got %d", len(state.Repos))
	}

	repoBName := filepath.Base(repoB)

	// Check that each environment has a correct entry for repoB.
	for _, envName := range []string{"a", "b"} {
		var found *RepoState
		for i := range state.Repos {
			if state.Repos[i].Path == repoB && state.Repos[i].Environment == envName {
				found = &state.Repos[i]
				break
			}
		}
		if found == nil {
			t.Fatalf("repoB entry for env %q not found in state", envName)
		}

		wantBranch := "repolab/ab-add/" + envName + "/" + repoBName
		if found.Branch != wantBranch {
			t.Errorf("env %s: Branch got %q, want %q", envName, found.Branch, wantBranch)
		}

		// Worktree must exist on disk.
		worktreeAbs := filepath.Join(labDir, found.WorktreePath)
		if _, err := os.Stat(worktreeAbs); err != nil {
			t.Errorf("env %s: worktree should exist at %s: %v", envName, worktreeAbs, err)
		}
	}

	// repoB should have 3 worktree entries: main + env-a + env-b.
	if count := worktreeCount(t, repoB); count != 3 {
		t.Errorf("expected 3 worktrees in repoB after AddRepo, got %d\n%s",
			count, worktreeListOutput(t, repoB))
	}
}

// TestRemoveRepo_Clean_RemovesWorktreeAndBranch verifies that RemoveRepo removes the
// repo from state, deletes its worktree directory, and leaves the source repo's main
// worktree intact.
func TestRemoveRepo_Clean_RemovesWorktreeAndBranch(t *testing.T) {
	repoA := initGitRepo(t)
	repoB := initGitRepo(t)
	labsDir := t.TempDir()

	labDir, err := Create(CreateOptions{
		Name:      "remove-lab",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repoA, repoB},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Record repoB's state before removal so we can verify cleanup.
	state, _ := ReadState(labDir)
	var repoBState RepoState
	for _, r := range state.Repos {
		if r.Path == repoB {
			repoBState = r
			break
		}
	}
	if repoBState.Branch == "" {
		t.Fatal("repoB not found in state before RemoveRepo")
	}

	err = RemoveRepo(RemoveRepoOptions{
		LabDir:    labDir,
		RepoNames: []string{repoBState.Name},
		Force:     true, // use force so local-only branch doesn't block us
	})
	if err != nil {
		t.Fatalf("RemoveRepo: %v", err)
	}

	// State must have exactly one repo remaining.
	state, err = ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState after RemoveRepo: %v", err)
	}
	if len(state.Repos) != 1 {
		t.Fatalf("expected 1 repo after RemoveRepo, got %d", len(state.Repos))
	}
	if state.Repos[0].Path != repoA {
		t.Errorf("expected repoA to remain, got path %q", state.Repos[0].Path)
	}

	// Worktree directory must not exist.
	worktreeAbs := filepath.Join(labDir, repoBState.WorktreePath)
	if _, err := os.Stat(worktreeAbs); err == nil {
		t.Error("worktree directory should not exist after RemoveRepo")
	}

	// Source repo should have only its main worktree.
	if count := worktreeCount(t, repoB); count != 1 {
		t.Errorf("expected 1 worktree in repoB after RemoveRepo, got %d", count)
	}
}

// TestRemoveRepo_Dirty_ReturnsErrUnsafe verifies that RemoveRepo (without --force)
// returns *ErrUnsafeWorktrees when the target worktree has uncommitted changes and
// leaves the state file unchanged.
func TestRemoveRepo_Dirty_ReturnsErrUnsafe(t *testing.T) {
	// Use a repo with a remote so the safety-check git commands run without error.
	repo := makeRepoWithRemote(t, "my-repo")
	labsDir := t.TempDir()

	labDir, err := Create(CreateOptions{
		Name:      "remove-dirty-lab",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repo},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	state, _ := ReadState(labDir)
	branch := state.Repos[0].Branch
	repoName := state.Repos[0].Name

	// Push the branch so NoUpstream doesn't interfere with the dirty-file check.
	mustGit(t, repo, "push", "-u", "origin", branch)

	// Write an uncommitted file to the worktree.
	worktreeAbs := filepath.Join(labDir, state.Repos[0].WorktreePath)
	if err := os.WriteFile(filepath.Join(worktreeAbs, "uncommitted.txt"), []byte("dirty"), 0o644); err != nil {
		t.Fatalf("writing dirty file: %v", err)
	}

	err = RemoveRepo(RemoveRepoOptions{
		LabDir:    labDir,
		RepoNames: []string{repoName},
		Force:     false,
	})

	var unsafeErr *ErrUnsafeWorktrees
	if !errors.As(err, &unsafeErr) {
		t.Fatalf("expected *ErrUnsafeWorktrees, got: %v (%T)", err, err)
	}

	// State must be unchanged.
	state, err = ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	if len(state.Repos) != 1 {
		t.Errorf("state should be unchanged after blocked RemoveRepo, expected 1 repo, got %d", len(state.Repos))
	}
}

func TestAddRepo_MultiEnv_RollsBackOnSecondEnvFailure(t *testing.T) {
	repoA := initGitRepo(t)
	repoB := initGitRepo(t)
	labsDir := t.TempDir()

	labDir, err := Create(CreateOptions{
		Name:      "ab-add-rollback",
		LabsDir:   labsDir,
		Template:  multiEnvTemplate(),
		RepoPaths: []string{repoA},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	state, err := ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	state.Environments = []string{"a", "../bad-env"}
	for i := range state.Repos {
		if state.Repos[i].Environment == "b" {
			state.Repos[i].Environment = "../bad-env"
		}
	}
	if err := WriteState(labDir, state); err != nil {
		t.Fatalf("WriteState: %v", err)
	}

	err = AddRepo(AddRepoOptions{
		LabDir:   labDir,
		RepoPath: repoB,
	})
	if err == nil {
		t.Fatal("expected AddRepo to fail in second environment")
	}

	if count := worktreeCount(t, repoB); count != 1 {
		t.Fatalf("expected repoB worktrees to be rolled back to HEAD only, got %d\n%s",
			count, worktreeListOutput(t, repoB))
	}

	state, err = ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState after AddRepo failure: %v", err)
	}
	for _, repo := range state.Repos {
		if repo.Path == repoB {
			t.Fatalf("repoB should not be present in state after rollback, got %+v", repo)
		}
	}
}

func TestRemoveRepo_PartialFailure_ReturnsRecoverableAndPersistsState(t *testing.T) {
	repoA := initGitRepo(t)
	repoB := initGitRepo(t)
	labsDir := t.TempDir()

	labDir, err := Create(CreateOptions{
		Name:      "remove-partial",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repoA, repoB},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	state, err := ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	repoBName := filepath.Base(repoB)
	for i := range state.Repos {
		if state.Repos[i].Path == repoB {
			state.Repos[i].Branch = "repolab/nonexistent/" + repoBName
		}
	}
	if err := WriteState(labDir, state); err != nil {
		t.Fatalf("WriteState: %v", err)
	}

	err = RemoveRepo(RemoveRepoOptions{
		LabDir:    labDir,
		RepoNames: []string{repoBName},
		Force:     true,
	})
	var incomplete *ErrRemoveRepoIncomplete
	if !errors.As(err, &incomplete) {
		t.Fatalf("expected *ErrRemoveRepoIncomplete, got: %v (%T)", err, err)
	}

	state, err = ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState after RemoveRepo: %v", err)
	}
	if len(state.Repos) != 1 {
		t.Fatalf("expected one repo remaining after partial failure, got %d", len(state.Repos))
	}
	if state.Repos[0].Path != repoA {
		t.Fatalf("expected repoA to remain, got %s", state.Repos[0].Path)
	}
	if count := worktreeCount(t, repoB); count != 1 {
		t.Fatalf("expected repoB worktree removed even on branch-delete failure, got %d", count)
	}
}

func TestRemoveRepo_InvalidStatePath_FailsBeforeMutation(t *testing.T) {
	repo := initGitRepo(t)
	labsDir := t.TempDir()

	labDir, err := Create(CreateOptions{
		Name:      "remove-invalid-path",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repo},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	state, err := ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	state.Repos[0].WorktreePath = "../escape"
	if err := WriteState(labDir, state); err != nil {
		t.Fatalf("WriteState: %v", err)
	}

	err = RemoveRepo(RemoveRepoOptions{
		LabDir:    labDir,
		RepoNames: []string{state.Repos[0].Name},
		Force:     true,
	})
	if err == nil || !strings.Contains(err.Error(), "validating lab state") {
		t.Fatalf("expected state validation error, got: %v", err)
	}

	if count := worktreeCount(t, repo); count != 2 {
		t.Fatalf("expected no mutation when state path is invalid, got %d", count)
	}
}

func TestAddRepo_InvalidStatePath_FailsBeforeMutation(t *testing.T) {
	repoA := initGitRepo(t)
	repoB := initGitRepo(t)
	labsDir := t.TempDir()

	labDir, err := Create(CreateOptions{
		Name:      "add-invalid-path",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repoA},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	state, err := ReadState(labDir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	state.WorktreeDir = "../escape"
	if err := WriteState(labDir, state); err != nil {
		t.Fatalf("WriteState: %v", err)
	}

	err = AddRepo(AddRepoOptions{
		LabDir:   labDir,
		RepoPath: repoB,
	})
	if err == nil || !strings.Contains(err.Error(), "validating lab state") {
		t.Fatalf("expected state validation error, got: %v", err)
	}

	if count := worktreeCount(t, repoB); count != 1 {
		t.Fatalf("expected no worktree mutations for repoB on invalid state path, got %d", count)
	}
}
