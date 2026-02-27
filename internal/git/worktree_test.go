package git

import "testing"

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
