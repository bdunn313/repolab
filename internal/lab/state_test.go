package lab

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteReadState_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	want := &State{
		Name:      "test-lab",
		CreatedAt: time.Now().UTC().Truncate(time.Second),
		Template:  "multi-repo",
		Repos: []RepoState{
			{
				Name:         "repo-a",
				Path:         "/code/repo-a",
				WorktreePath: "repos/repo-a",
				Branch:       "repolab/test-lab/repo-a",
			},
		},
	}

	if err := WriteState(dir, want); err != nil {
		t.Fatalf("WriteState: %v", err)
	}

	got, err := ReadState(dir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}

	if got.Name != want.Name {
		t.Errorf("Name: got %q, want %q", got.Name, want.Name)
	}
	if got.Template != want.Template {
		t.Errorf("Template: got %q, want %q", got.Template, want.Template)
	}
	if !got.CreatedAt.Equal(want.CreatedAt) {
		t.Errorf("CreatedAt: got %v, want %v", got.CreatedAt, want.CreatedAt)
	}
	if len(got.Repos) != len(want.Repos) {
		t.Fatalf("Repos len: got %d, want %d", len(got.Repos), len(want.Repos))
	}
	r := got.Repos[0]
	w := want.Repos[0]
	if r.Name != w.Name || r.Path != w.Path || r.WorktreePath != w.WorktreePath || r.Branch != w.Branch {
		t.Errorf("Repos[0]: got %+v, want %+v", r, w)
	}
}

func TestWriteState_CreatesFile(t *testing.T) {
	dir := t.TempDir()
	if err := WriteState(dir, &State{Name: "x"}); err != nil {
		t.Fatalf("WriteState: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".repolab.yml")); err != nil {
		t.Error("expected .repolab.yml to exist")
	}
}

func TestReadState_MissingFile(t *testing.T) {
	_, err := ReadState(t.TempDir())
	if err == nil {
		t.Error("expected error for missing state file")
	}
}

func TestWriteReadState_EmptyRepos(t *testing.T) {
	dir := t.TempDir()
	want := &State{
		Name:      "empty-lab",
		CreatedAt: time.Now().UTC().Truncate(time.Second),
		Template:  "multi-repo",
		Repos:     []RepoState{},
	}

	if err := WriteState(dir, want); err != nil {
		t.Fatalf("WriteState: %v", err)
	}

	got, err := ReadState(dir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	if got.Name != want.Name {
		t.Errorf("Name: got %q, want %q", got.Name, want.Name)
	}
	// Either nil or empty slice is acceptable — just confirm no panic
	_ = got.Repos
}
