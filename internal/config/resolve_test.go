package config

import (
	"strings"
	"testing"
)

func TestResolveRepoNames_UniqueNames(t *testing.T) {
	repos := []RepoEntry{
		{Path: "/code/alpha"},
		{Path: "/code/bravo"},
	}
	paths, err := ResolveRepoNames("alpha,bravo", repos)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("expected 2 paths, got %d", len(paths))
	}
	if paths[0] != "/code/alpha" || paths[1] != "/code/bravo" {
		t.Errorf("unexpected paths: %v", paths)
	}
}

func TestResolveRepoNames_DuplicateBasename(t *testing.T) {
	repos := []RepoEntry{
		{Path: "/home/user/projects/myapp"},
		{Path: "/opt/forks/myapp"},
	}
	_, err := ResolveRepoNames("myapp", repos)
	if err == nil {
		t.Fatal("expected ambiguity error, got nil")
	}
	if !strings.Contains(err.Error(), "ambiguous") {
		t.Errorf("expected error to mention 'ambiguous', got: %v", err)
	}
	if !strings.Contains(err.Error(), "/home/user/projects/myapp") {
		t.Errorf("expected error to list colliding paths, got: %v", err)
	}
	if !strings.Contains(err.Error(), "/opt/forks/myapp") {
		t.Errorf("expected error to list colliding paths, got: %v", err)
	}
}

func TestResolveRepoNames_DuplicateDetectedEvenWhenNotRequested(t *testing.T) {
	// Ambiguity is detected at lookup-build time, even if the user
	// requests a different (unambiguous) repo name.
	repos := []RepoEntry{
		{Path: "/a/dup"},
		{Path: "/b/dup"},
		{Path: "/c/unique"},
	}
	_, err := ResolveRepoNames("unique", repos)
	if err == nil {
		t.Fatal("expected ambiguity error even when requesting non-colliding name")
	}
	if !strings.Contains(err.Error(), "ambiguous") {
		t.Errorf("expected 'ambiguous' in error, got: %v", err)
	}
}

func TestResolveRepoNames_UnknownName(t *testing.T) {
	repos := []RepoEntry{
		{Path: "/code/alpha"},
	}
	_, err := ResolveRepoNames("nope", repos)
	if err == nil {
		t.Fatal("expected error for unknown repo")
	}
	if !strings.Contains(err.Error(), "unknown") {
		t.Errorf("expected 'unknown' in error, got: %v", err)
	}
}

func TestResolveRepoNames_EmptyInput(t *testing.T) {
	repos := []RepoEntry{
		{Path: "/code/alpha"},
	}
	_, err := ResolveRepoNames("", repos)
	if err == nil {
		t.Fatal("expected error for empty input")
	}
	if !strings.Contains(err.Error(), "no repos specified") {
		t.Errorf("expected 'no repos specified' in error, got: %v", err)
	}
}

func TestResolveRepoNames_WhitespaceHandling(t *testing.T) {
	repos := []RepoEntry{
		{Path: "/code/alpha"},
		{Path: "/code/bravo"},
	}
	paths, err := ResolveRepoNames(" alpha , bravo ", repos)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("expected 2 paths, got %d", len(paths))
	}
}

func TestRepoDisplayName(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"/code/myrepo", "myrepo"},
		{"/code/myrepo.git", "myrepo"},
		{"/code/plain", "plain"},
	}
	for _, tt := range tests {
		got := RepoDisplayName(tt.path)
		if got != tt.want {
			t.Errorf("RepoDisplayName(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}
