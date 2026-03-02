package git

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestIsRepo_ValidRepo(t *testing.T) {
	dir := t.TempDir()
	if err := exec.Command("git", "init", dir).Run(); err != nil {
		t.Fatalf("git init: %v", err)
	}
	if !IsRepo(dir) {
		t.Errorf("IsRepo(%q) = false, want true for initialized git repo", dir)
	}
}

func TestIsRepo_NotARepo(t *testing.T) {
	dir := t.TempDir()
	if IsRepo(dir) {
		t.Errorf("IsRepo(%q) = true, want false for plain directory", dir)
	}
}

func TestIsRepo_Worktree(t *testing.T) {
	// Create a base repo with a commit so a worktree can be added.
	base := t.TempDir()
	wt := t.TempDir()
	cmds := [][]string{
		{"git", "-C", base, "init"},
		{"git", "-C", base, "commit", "--allow-empty", "-m", "init"},
		{"git", "-C", base, "worktree", "add", wt, "HEAD"},
	}
	for _, args := range cmds {
		if out, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}

	// A worktree has a .git file (not directory); IsRepo must still return true.
	if !IsRepo(wt) {
		t.Errorf("IsRepo(%q) = false, want true for git worktree", filepath.Base(wt))
	}
}

func TestValidateLabName(t *testing.T) {
	cases := []struct {
		name    string
		wantErr bool
	}{
		{"auth-fix", false},
		{"feature.1", false},
		{"my_lab", false},
		{"HEAD", false},
		{"a", false},
		{"", true},
		{"my lab", true},
		{"fix/thing", true},
		{"a..b", true},
		{"name.lock", true},
		{"-bad-start", true},
		{".bad-start", true},
	}
	for _, tc := range cases {
		err := ValidateLabName(tc.name)
		if tc.wantErr && err == nil {
			t.Errorf("ValidateLabName(%q): expected error, got nil", tc.name)
		}
		if !tc.wantErr && err != nil {
			t.Errorf("ValidateLabName(%q): unexpected error: %v", tc.name, err)
		}
	}
}

func TestBranchName(t *testing.T) {
	cases := []struct{ lab, repo, want string }{
		{"my-lab", "repo-a", "repolab/my-lab/repo-a"},
		{"lab-with-dashes", "my-repo", "repolab/lab-with-dashes/my-repo"},
		{"x", "y", "repolab/x/y"},
	}
	for _, tc := range cases {
		if got := BranchName(tc.lab, tc.repo); got != tc.want {
			t.Errorf("BranchName(%q, %q) = %q, want %q", tc.lab, tc.repo, got, tc.want)
		}
	}
}

func TestEnvBranchName(t *testing.T) {
	cases := []struct{ lab, env, repo, want string }{
		{"my-lab", "a", "repo-x", "repolab/my-lab/a/repo-x"},
		{"lab", "env-a", "svc", "repolab/lab/env-a/svc"},
		{"x", "b", "y", "repolab/x/b/y"},
	}
	for _, tc := range cases {
		if got := EnvBranchName(tc.lab, tc.env, tc.repo); got != tc.want {
			t.Errorf("EnvBranchName(%q, %q, %q) = %q, want %q", tc.lab, tc.env, tc.repo, got, tc.want)
		}
	}
}

func TestRepoName(t *testing.T) {
	cases := []struct{ path, want string }{
		{"/Users/brad/Code/repo-a", "repo-a"},
		{"/Users/brad/Code/my.repo.git", "my.repo"},
		{"repo-b", "repo-b"},
		{"/code/plain", "plain"},
	}
	for _, tc := range cases {
		if got := RepoName(tc.path); got != tc.want {
			t.Errorf("RepoName(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}
