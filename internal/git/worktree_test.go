package git

import (
	"testing"
)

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
