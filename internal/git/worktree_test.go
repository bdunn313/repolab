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
		{"git", "-C", base, "config", "user.email", "test@test.com"},
		{"git", "-C", base, "config", "user.name", "Test"},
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

func TestFormatBranch(t *testing.T) {
	cases := []struct {
		name       string
		format     string
		labName    string
		repoName   string
		envName    string
		customVars map[string]string
		want       string
		wantErr    bool
	}{
		{
			name:    "default format uses lab name",
			format:  "",
			labName: "my-lab",
			want:    "my-lab",
		},
		{
			name:    "custom prefix",
			format:  "feat/{{.LabName}}",
			labName: "my-lab",
			want:    "feat/my-lab",
		},
		{
			name:     "env suffix appended for multi-env",
			format:   "feat/{{.LabName}}",
			labName:  "my-lab",
			envName:  "a",
			want:     "feat/my-lab/a",
		},
		{
			name:    "literal string (no template vars)",
			format:  "fix/JIRA-1234",
			labName: "my-lab",
			want:    "fix/JIRA-1234",
		},
		{
			name:     "repo name in format",
			format:   "{{.LabName}}/{{.RepoName}}",
			labName:  "my-lab",
			repoName: "repo-a",
			want:     "my-lab/repo-a",
		},
		{
			name:       "custom vars in format",
			format:     "feat/{{.Custom.ticket}}",
			labName:    "my-lab",
			customVars: map[string]string{"ticket": "JIRA-42"},
			want:       "feat/JIRA-42",
		},
		{
			name:    "invalid template syntax",
			format:  "{{.BadTemplate",
			labName: "x",
			wantErr: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := FormatBranch(tc.format, tc.labName, tc.repoName, tc.envName, tc.customVars)
			if tc.wantErr {
				if err == nil {
					t.Errorf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("FormatBranch(%q, %q, %q, %q) = %q, want %q",
					tc.format, tc.labName, tc.repoName, tc.envName, got, tc.want)
			}
		})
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
