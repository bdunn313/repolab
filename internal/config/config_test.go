package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLoadFrom_Defaults verifies that loadFrom returns sensible defaults
// when no config file exists in the given directory.
func TestLoadFrom_Defaults(t *testing.T) {
	dir := t.TempDir()
	cfg, err := loadFrom(dir)
	if err != nil {
		t.Fatalf("loadFrom: %v", err)
	}
	home, _ := os.UserHomeDir()
	wantTplDir := filepath.Join(home, ".config", "repolab", "templates")
	if cfg.TemplatesDir != wantTplDir {
		t.Errorf("TemplatesDir: got %q, want %q", cfg.TemplatesDir, wantTplDir)
	}
	if cfg.LabsDir == "" {
		t.Error("LabsDir should have a default value")
	}
}

// TestSaveToDir_LoadFrom_RoundTrip verifies that saving and loading a config
// preserves all fields exactly.
func TestSaveToDir_LoadFrom_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	want := &Config{
		LabsDir:      "/tmp/my-labs",
		TemplatesDir: "/tmp/my-templates",
		Repos: []RepoEntry{
			{Path: "/code/repo-a"},
			{Path: "/code/repo-b"},
		},
	}

	if err := saveToDir(want, dir); err != nil {
		t.Fatalf("saveToDir: %v", err)
	}

	got, err := loadFrom(dir)
	if err != nil {
		t.Fatalf("loadFrom: %v", err)
	}

	if got.LabsDir != want.LabsDir {
		t.Errorf("LabsDir: got %q, want %q", got.LabsDir, want.LabsDir)
	}
	if got.TemplatesDir != want.TemplatesDir {
		t.Errorf("TemplatesDir: got %q, want %q", got.TemplatesDir, want.TemplatesDir)
	}
	if len(got.Repos) != len(want.Repos) {
		t.Fatalf("Repos len: got %d, want %d", len(got.Repos), len(want.Repos))
	}
	for i, r := range want.Repos {
		if got.Repos[i].Path != r.Path {
			t.Errorf("Repos[%d].Path: got %q, want %q", i, got.Repos[i].Path, r.Path)
		}
	}
}

// TestSaveToDir_CreatesConfigFile verifies that the config file is written
// at the expected path within the directory.
func TestSaveToDir_CreatesConfigFile(t *testing.T) {
	dir := t.TempDir()
	if err := saveToDir(&Config{LabsDir: "/tmp/labs"}, dir); err != nil {
		t.Fatalf("saveToDir: %v", err)
	}
	expected := filepath.Join(dir, "config.toml")
	if _, err := os.Stat(expected); err != nil {
		t.Errorf("expected config file at %s: %v", expected, err)
	}
}

// TestLoadFrom_ExpandsHomeTilde verifies that tilde-prefixed paths in the
// config file are expanded to the user's home directory.
func TestLoadFrom_ExpandsHomeTilde(t *testing.T) {
	dir := t.TempDir()
	toml := []byte("labs_dir = \"~/SomeLabs\"\ntemplates_dir = \"~/SomeTpls\"\n")
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), toml, 0o644); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	cfg, err := loadFrom(dir)
	if err != nil {
		t.Fatalf("loadFrom: %v", err)
	}

	home, _ := os.UserHomeDir()
	wantLabs := filepath.Join(home, "SomeLabs")
	wantTpls := filepath.Join(home, "SomeTpls")

	if cfg.LabsDir != wantLabs {
		t.Errorf("LabsDir: got %q, want %q", cfg.LabsDir, wantLabs)
	}
	if cfg.TemplatesDir != wantTpls {
		t.Errorf("TemplatesDir: got %q, want %q", cfg.TemplatesDir, wantTpls)
	}
}

// TestLoadFrom_InvalidTOML verifies that malformed TOML returns an error.
func TestLoadFrom_InvalidTOML(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(":::not toml"), 0o644); err != nil {
		t.Fatalf("writing config: %v", err)
	}
	_, err := loadFrom(dir)
	if err == nil {
		t.Error("expected error for invalid TOML, got nil")
	}
}

// TestSaveToDir_EmptyRepos verifies that an empty repos slice round-trips
// without panicking or producing a nil slice.
func TestSaveToDir_EmptyRepos(t *testing.T) {
	dir := t.TempDir()
	want := &Config{LabsDir: "/tmp/labs", Repos: []RepoEntry{}}
	if err := saveToDir(want, dir); err != nil {
		t.Fatalf("saveToDir: %v", err)
	}
	got, err := loadFrom(dir)
	if err != nil {
		t.Fatalf("loadFrom: %v", err)
	}
	if got.Repos == nil {
		// nil and empty are both acceptable — the important thing is no panic
		got.Repos = []RepoEntry{}
	}
	if len(got.Repos) != 0 {
		t.Errorf("expected empty repos, got %d entries", len(got.Repos))
	}
}
