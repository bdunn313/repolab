package config

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDir verifies Dir() joins $HOME with .config/repolab.
func TestDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir, err := Dir()
	if err != nil {
		t.Fatalf("Dir: %v", err)
	}
	want := filepath.Join(home, ".config", "repolab")
	if dir != want {
		t.Errorf("Dir() = %q, want %q", dir, want)
	}
}

// TestLoad_NoConfigFile verifies Load() returns defaults when no config
// file exists yet under $HOME/.config/repolab.
func TestLoad_NoConfigFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	wantLabs := filepath.Join(home, "Labs")
	if cfg.LabsDir != wantLabs {
		t.Errorf("LabsDir = %q, want %q", cfg.LabsDir, wantLabs)
	}
}

// TestLoad_ExistingConfigFile verifies Load() reads a config file previously
// written at the real $HOME/.config/repolab location.
func TestLoad_ExistingConfigFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	cfgDir := filepath.Join(home, ".config", "repolab")
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	toml := []byte("labs_dir = \"/tmp/custom-labs\"\n")
	if err := os.WriteFile(filepath.Join(cfgDir, "config.toml"), toml, 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.LabsDir != "/tmp/custom-labs" {
		t.Errorf("LabsDir = %q, want /tmp/custom-labs", cfg.LabsDir)
	}
}

// TestSave_WritesToHomeConfigDir verifies Save() writes the config file at
// $HOME/.config/repolab/config.toml and that Load() reads it back.
func TestSave_WritesToHomeConfigDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	cfg := &Config{
		LabsDir:      "/tmp/saved-labs",
		TemplatesDir: "/tmp/saved-tpls",
		Repos:        []RepoEntry{{Path: "/code/repo-a"}},
	}
	if err := Save(cfg); err != nil {
		t.Fatalf("Save: %v", err)
	}

	expected := filepath.Join(home, ".config", "repolab", "config.toml")
	if _, err := os.Stat(expected); err != nil {
		t.Fatalf("expected config file at %s: %v", expected, err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.LabsDir != cfg.LabsDir {
		t.Errorf("LabsDir = %q, want %q", got.LabsDir, cfg.LabsDir)
	}
	if len(got.Repos) != 1 || got.Repos[0].Path != "/code/repo-a" {
		t.Errorf("Repos = %v, want [{/code/repo-a}]", got.Repos)
	}
}

// TestAddRepo_AppendsAndPersists verifies AddRepo() loads the existing
// config, appends the new repo, and persists it so a subsequent Load()
// sees the change.
func TestAddRepo_AppendsAndPersists(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if err := AddRepo("/code/repo-a"); err != nil {
		t.Fatalf("AddRepo(repo-a): %v", err)
	}
	if err := AddRepo("/code/repo-b"); err != nil {
		t.Fatalf("AddRepo(repo-b): %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.Repos) != 2 {
		t.Fatalf("Repos len = %d, want 2", len(cfg.Repos))
	}
	if cfg.Repos[0].Path != "/code/repo-a" || cfg.Repos[1].Path != "/code/repo-b" {
		t.Errorf("Repos = %v, want [repo-a repo-b]", cfg.Repos)
	}
}

// TestRemoveRepo_RemovesAndPersists verifies RemoveRepo() filters out the
// matching path and persists the remaining repos.
func TestRemoveRepo_RemovesAndPersists(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if err := AddRepo("/code/repo-a"); err != nil {
		t.Fatalf("AddRepo(repo-a): %v", err)
	}
	if err := AddRepo("/code/repo-b"); err != nil {
		t.Fatalf("AddRepo(repo-b): %v", err)
	}
	if err := RemoveRepo("/code/repo-a"); err != nil {
		t.Fatalf("RemoveRepo(repo-a): %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.Repos) != 1 || cfg.Repos[0].Path != "/code/repo-b" {
		t.Errorf("Repos = %v, want [repo-b]", cfg.Repos)
	}
}

// TestRemoveRepo_NoMatchLeavesReposUnchanged verifies RemoveRepo() is a
// no-op (aside from a re-save) when the path isn't registered.
func TestRemoveRepo_NoMatchLeavesReposUnchanged(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if err := AddRepo("/code/repo-a"); err != nil {
		t.Fatalf("AddRepo(repo-a): %v", err)
	}
	if err := RemoveRepo("/code/does-not-exist"); err != nil {
		t.Fatalf("RemoveRepo: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.Repos) != 1 || cfg.Repos[0].Path != "/code/repo-a" {
		t.Errorf("Repos = %v, want [repo-a]", cfg.Repos)
	}
}
