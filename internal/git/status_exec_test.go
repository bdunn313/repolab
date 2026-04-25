package git

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHasUncommittedChanges_CleanThenDirty(t *testing.T) {
	repo := initRepo(t)

	dirty, err := HasUncommittedChanges(repo)
	if err != nil {
		t.Fatalf("HasUncommittedChanges: %v", err)
	}
	if dirty {
		t.Error("clean repo reported dirty")
	}

	if err := os.WriteFile(filepath.Join(repo, "new.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	dirty, err = HasUncommittedChanges(repo)
	if err != nil {
		t.Fatalf("HasUncommittedChanges: %v", err)
	}
	if !dirty {
		t.Error("repo with untracked file reported clean")
	}
}

func TestHasUncommittedChanges_InvalidPath(t *testing.T) {
	_, err := HasUncommittedChanges(filepath.Join(t.TempDir(), "nope"))
	if err == nil {
		t.Error("expected error for non-repo path")
	}
}

func TestHasUpstream_NoRemote(t *testing.T) {
	repo := initRepo(t)
	has, err := HasUpstream(repo, "main")
	if err != nil {
		t.Fatalf("HasUpstream: %v", err)
	}
	if has {
		t.Error("expected false for branch with no upstream")
	}
}

func TestHasUpstream_WithRemote(t *testing.T) {
	repo := initRepoWithRemote(t)
	has, err := HasUpstream(repo, "main")
	if err != nil {
		t.Fatalf("HasUpstream: %v", err)
	}
	if !has {
		t.Error("expected true for branch pushed to origin with -u")
	}
}

func TestDefaultRemoteBranch_Fallback(t *testing.T) {
	repo := initRepo(t)
	got := DefaultRemoteBranch(repo)
	if got != "origin/main" {
		t.Errorf("fallback: got %q, want origin/main", got)
	}
}

func TestDefaultRemoteBranch_WithOriginHead(t *testing.T) {
	repo := initRepoWithRemote(t)
	got := DefaultRemoteBranch(repo)
	if got != "origin/main" {
		t.Errorf("got %q, want origin/main", got)
	}
}

func TestUnmergedCommits_FullyMerged(t *testing.T) {
	repo := initRepoWithRemote(t)
	got, err := UnmergedCommits(repo, "main", "origin/main")
	if err != nil {
		t.Fatalf("UnmergedCommits: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected 0 unmerged on fresh branch, got %v", got)
	}
}

func TestUnmergedCommits_AheadOfBase(t *testing.T) {
	repo := initRepoWithRemote(t)
	runGit(t, repo, "checkout", "-b", "feature")
	runGit(t, repo, "commit", "--allow-empty", "-m", "feature work")
	got, err := UnmergedCommits(repo, "feature", "origin/main")
	if err != nil {
		t.Fatalf("UnmergedCommits: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("expected 1 unmerged commit, got %d: %v", len(got), got)
	}
}

func TestUnmergedCommits_InvalidRef(t *testing.T) {
	repo := initRepo(t)
	_, err := UnmergedCommits(repo, "nonexistent", "also-nonexistent")
	if err == nil {
		t.Error("expected error for invalid refs")
	}
}

func TestOutOfDateCommits_NoUpstream(t *testing.T) {
	repo := initRepo(t)
	got, err := OutOfDateCommits(repo, "main")
	if err != nil {
		t.Fatalf("OutOfDateCommits: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil for no-upstream branch, got %v", got)
	}
}

func TestOutOfDateCommits_UpToDate(t *testing.T) {
	repo := initRepoWithRemote(t)
	got, err := OutOfDateCommits(repo, "main")
	if err != nil {
		t.Fatalf("OutOfDateCommits: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected 0 behind, got %v", got)
	}
}

func TestOutOfDateCommits_Behind(t *testing.T) {
	repo := initRepoWithRemote(t)

	// Make a second clone that pushes a new commit, so origin/main moves ahead.
	runGit(t, repo, "commit", "--allow-empty", "-m", "c1")
	runGit(t, repo, "push", "origin", "main")

	// Reset local main to first commit so origin/main is ahead.
	runGit(t, repo, "reset", "--hard", "HEAD~1")
	runGit(t, repo, "fetch", "origin")

	got, err := OutOfDateCommits(repo, "main")
	if err != nil {
		t.Fatalf("OutOfDateCommits: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("expected 1 commit behind, got %d: %v", len(got), got)
	}
}

func TestCheckWorktree_Clean(t *testing.T) {
	repo := initRepoWithRemote(t)
	wt := filepath.Join(t.TempDir(), "wt")
	branch := "main"
	// Use main directly (already has upstream). Treat repo itself as worktree for status check.
	s, err := CheckWorktree(repo, repo, branch)
	if err != nil {
		t.Fatalf("CheckWorktree: %v", err)
	}
	if !s.IsClean() {
		t.Errorf("expected clean, got %+v", s)
	}
	_ = wt
}

func TestCheckWorktree_DirtyAndNoUpstream(t *testing.T) {
	repo := initRepoWithRemote(t)
	runGit(t, repo, "checkout", "-b", "feature-noupstream")
	if err := os.WriteFile(filepath.Join(repo, "dirty.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := CheckWorktree(repo, repo, "feature-noupstream")
	if err != nil {
		t.Fatalf("CheckWorktree: %v", err)
	}
	if s.IsClean() {
		t.Error("expected not clean")
	}
	if !s.UncommittedFiles {
		t.Error("expected UncommittedFiles=true")
	}
	if !s.NoUpstream {
		t.Error("expected NoUpstream=true (no push yet)")
	}
}
