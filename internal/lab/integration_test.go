package lab

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/bdunn313/repolab/internal/config"
)

// TestIntegration_FullLifecycle exercises the full config→register→create→list→teardown
// loop on throwaway git repos in a temp dir. Verifies that the layers wire together
// correctly end-to-end. Uses an isolated HOME so the user's real ~/.config is untouched.
// §V12
func TestIntegration_FullLifecycle(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	labsDir := filepath.Join(tmpHome, "Labs")
	if err := os.MkdirAll(labsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	repoA := initGitRepo(t)
	repoB := initGitRepo(t)

	// 1. Config load returns defaults (labs_dir under tmp HOME).
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if cfg.LabsDir != filepath.Join(tmpHome, "Labs") {
		t.Errorf("default LabsDir: got %q, want %q", cfg.LabsDir, filepath.Join(tmpHome, "Labs"))
	}

	// 2. Register both repos via config.AddRepo.
	if err := config.AddRepo(repoA); err != nil {
		t.Fatalf("config.AddRepo(A): %v", err)
	}
	if err := config.AddRepo(repoB); err != nil {
		t.Fatalf("config.AddRepo(B): %v", err)
	}

	cfg, err = config.Load()
	if err != nil {
		t.Fatalf("config.Load after AddRepo: %v", err)
	}
	if len(cfg.Repos) != 2 {
		t.Fatalf("Repos: got %d, want 2", len(cfg.Repos))
	}

	// 3. Create a lab with both repos.
	labDir, err := Create(CreateOptions{
		Name:      "integration",
		LabsDir:   labsDir,
		Template:  minimalTemplate(),
		RepoPaths: []string{repoA, repoB},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := os.Stat(labDir); err != nil {
		t.Fatalf("lab dir missing: %v", err)
	}

	// Source repos each gain a worktree entry.
	for _, r := range []string{repoA, repoB} {
		if n := worktreeCount(t, r); n != 2 {
			t.Errorf("after Create, %s worktree count = %d, want 2", r, n)
		}
	}

	// 4. List finds the lab.
	labs, err := List(labsDir)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(labs) != 1 {
		t.Fatalf("List: got %d labs, want 1", len(labs))
	}
	if labs[0].Name != "integration" {
		t.Errorf("List[0].Name: got %q, want integration", labs[0].Name)
	}
	if len(labs[0].Repos) != 2 {
		t.Errorf("List[0].Repos: got %d, want 2", len(labs[0].Repos))
	}

	// Lab branches must exist in source repos.
	for _, r := range []string{repoA, repoB} {
		if !branchExists(t, r, "integration") {
			t.Errorf("expected branch %q in %s", "integration", r)
		}
	}

	// 5. Teardown (force=true to skip upstream safety check on throwaway repos).
	if err := Teardown(TeardownOptions{
		Name:    "integration",
		LabsDir: labsDir,
		Force:   true,
	}); err != nil {
		t.Fatalf("Teardown: %v", err)
	}

	// Lab dir removed.
	if _, err := os.Stat(labDir); !os.IsNotExist(err) {
		t.Errorf("lab dir should be removed, stat err: %v", err)
	}

	// Source repos back to single worktree entry.
	for _, r := range []string{repoA, repoB} {
		if n := worktreeCount(t, r); n != 1 {
			t.Errorf("after Teardown, %s worktree count = %d, want 1", r, n)
		}
	}

	// Lab branches deleted.
	for _, r := range []string{repoA, repoB} {
		if branchExists(t, r, "integration") {
			t.Errorf("branch %q should be deleted in %s", "integration", r)
		}
	}

	// 6. List now empty.
	labs, err = List(labsDir)
	if err != nil {
		t.Fatalf("List after Teardown: %v", err)
	}
	if len(labs) != 0 {
		t.Errorf("List after Teardown: got %d labs, want 0", len(labs))
	}
}

// branchExists reports whether branch is present in the given repo.
func branchExists(t *testing.T, repoDir, branch string) bool {
	t.Helper()
	cmd := exec.Command("git", "-C", repoDir, "show-ref", "--verify", "--quiet", "refs/heads/"+branch)
	return cmd.Run() == nil
}
