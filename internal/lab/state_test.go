package lab

import (
	"os"
	"path/filepath"
	"strings"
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

func TestWriteReadState_WithEnvironment(t *testing.T) {
	// Verify that RepoState.Environment round-trips correctly (A/B labs).
	dir := t.TempDir()
	want := &State{
		Name:      "ab-lab",
		CreatedAt: time.Now().UTC().Truncate(time.Second),
		Template:  "ab-test",
		Repos: []RepoState{
			{
				Name:         "repo-a",
				Path:         "/code/repo-a",
				WorktreePath: "env-a/repos/repo-a",
				Branch:       "repolab/ab-lab/a/repo-a",
				Environment:  "a",
			},
			{
				Name:         "repo-a",
				Path:         "/code/repo-a",
				WorktreePath: "env-b/repos/repo-a",
				Branch:       "repolab/ab-lab/b/repo-a",
				Environment:  "b",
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
	if len(got.Repos) != 2 {
		t.Fatalf("Repos len: got %d, want 2", len(got.Repos))
	}
	if got.Repos[0].Environment != "a" {
		t.Errorf("Repos[0].Environment: got %q, want \"a\"", got.Repos[0].Environment)
	}
	if got.Repos[1].Environment != "b" {
		t.Errorf("Repos[1].Environment: got %q, want \"b\"", got.Repos[1].Environment)
	}
}

func TestWriteReadState_SingleEnvHasNoEnvironmentField(t *testing.T) {
	// Single-env labs must not write an environment field (zero value omitempty).
	dir := t.TempDir()
	state := &State{
		Name:     "simple-lab",
		Template: "multi-repo",
		Repos: []RepoState{
			{Name: "r", Path: "/r", WorktreePath: "repos/r", Branch: "repolab/simple-lab/r"},
		},
	}
	if err := WriteState(dir, state); err != nil {
		t.Fatalf("WriteState: %v", err)
	}
	got, err := ReadState(dir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	if got.Repos[0].Environment != "" {
		t.Errorf("expected empty Environment for single-env lab, got %q", got.Repos[0].Environment)
	}
}

func TestWriteReadState_EnvironmentsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	want := &State{
		Name:         "ab-lab",
		CreatedAt:    time.Now().UTC().Truncate(time.Second),
		Template:     "ab-test",
		Environments: []string{"a", "b"},
		Repos: []RepoState{
			{
				Name:         "repo-a",
				Path:         "/code/repo-a",
				WorktreePath: "env-a/repos/repo-a",
				Branch:       "repolab/ab-lab/a/repo-a",
				Environment:  "a",
			},
			{
				Name:         "repo-a",
				Path:         "/code/repo-a",
				WorktreePath: "env-b/repos/repo-a",
				Branch:       "repolab/ab-lab/b/repo-a",
				Environment:  "b",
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
	if len(got.Environments) != 2 {
		t.Fatalf("Environments len: got %d, want 2", len(got.Environments))
	}
	if got.Environments[0] != "a" || got.Environments[1] != "b" {
		t.Errorf("Environments: got %v, want [a b]", got.Environments)
	}
}

func TestWriteReadState_SingleEnvOmitsEnvironments(t *testing.T) {
	dir := t.TempDir()
	state := &State{
		Name:     "simple-lab",
		Template: "multi-repo",
		Repos: []RepoState{
			{Name: "r", Path: "/r", WorktreePath: "repos/r", Branch: "repolab/simple-lab/r"},
		},
	}
	if err := WriteState(dir, state); err != nil {
		t.Fatalf("WriteState: %v", err)
	}
	got, err := ReadState(dir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	if len(got.Environments) != 0 {
		t.Errorf("expected empty Environments for single-env lab, got %v", got.Environments)
	}
}

func TestWriteReadState_CustomVarsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	want := &State{
		Name:      "custom-lab",
		CreatedAt: time.Now().UTC().Truncate(time.Second),
		Template:  "my-template",
		CustomVars: map[string]string{
			"ProjectName": "Foo",
			"Model":       "claude",
		},
		Repos: []RepoState{
			{Name: "r", Path: "/r", WorktreePath: "repos/r", Branch: "repolab/custom-lab/r"},
		},
	}

	if err := WriteState(dir, want); err != nil {
		t.Fatalf("WriteState: %v", err)
	}
	got, err := ReadState(dir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	if len(got.CustomVars) != 2 {
		t.Fatalf("CustomVars len: got %d, want 2", len(got.CustomVars))
	}
	if got.CustomVars["ProjectName"] != "Foo" {
		t.Errorf("CustomVars[ProjectName]: got %q, want Foo", got.CustomVars["ProjectName"])
	}
	if got.CustomVars["Model"] != "claude" {
		t.Errorf("CustomVars[Model]: got %q, want claude", got.CustomVars["Model"])
	}
}

func TestWriteReadState_NoCustomVarsOmitted(t *testing.T) {
	dir := t.TempDir()
	state := &State{
		Name:     "no-vars-lab",
		Template: "multi-repo",
		Repos:    []RepoState{{Name: "r", Path: "/r", WorktreePath: "repos/r", Branch: "repolab/no-vars-lab/r"}},
	}
	if err := WriteState(dir, state); err != nil {
		t.Fatalf("WriteState: %v", err)
	}
	got, err := ReadState(dir)
	if err != nil {
		t.Fatalf("ReadState: %v", err)
	}
	if len(got.CustomVars) != 0 {
		t.Errorf("expected no CustomVars, got: %v", got.CustomVars)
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

func TestReadState_RejectsAbsoluteWorktreePath(t *testing.T) {
	dir := t.TempDir()
	state := &State{
		Name:      "bad-lab",
		CreatedAt: time.Now().UTC().Truncate(time.Second),
		Template:  "multi-repo",
		Repos: []RepoState{
			{Name: "r", Path: "/r", WorktreePath: "/tmp/escape", Branch: "repolab/bad-lab/r"},
		},
	}
	if err := WriteState(dir, state); err != nil {
		t.Fatalf("WriteState: %v", err)
	}

	_, err := ReadState(dir)
	if err == nil || !strings.Contains(err.Error(), "invalid worktree_path") {
		t.Fatalf("expected invalid worktree_path error, got: %v", err)
	}
}

func TestReadState_RejectsTraversalWorktreePath(t *testing.T) {
	dir := t.TempDir()
	state := &State{
		Name:      "bad-lab",
		CreatedAt: time.Now().UTC().Truncate(time.Second),
		Template:  "multi-repo",
		Repos: []RepoState{
			{Name: "r", Path: "/r", WorktreePath: "../escape", Branch: "repolab/bad-lab/r"},
		},
	}
	if err := WriteState(dir, state); err != nil {
		t.Fatalf("WriteState: %v", err)
	}

	_, err := ReadState(dir)
	if err == nil || !strings.Contains(err.Error(), "invalid worktree_path") {
		t.Fatalf("expected invalid worktree_path error, got: %v", err)
	}
}
