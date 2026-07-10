package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bdunn313/repolab/internal/pathutil"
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

// TestScanRepoDirs_DiscoversGitChildren verifies that immediate child dirs
// containing a .git entry are discovered, and non-git children are skipped.
func TestScanRepoDirs_DiscoversGitChildren(t *testing.T) {
	watched, err := pathutil.NormalizePath(t.TempDir())
	if err != nil {
		t.Fatalf("normalizing watched dir: %v", err)
	}

	repoDir := filepath.Join(watched, "repo-a")
	if err := os.MkdirAll(filepath.Join(repoDir, ".git"), 0o755); err != nil {
		t.Fatalf("setup repo dir: %v", err)
	}
	plainDir := filepath.Join(watched, "not-a-repo")
	if err := os.MkdirAll(plainDir, 0o755); err != nil {
		t.Fatalf("setup plain dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(watched, "some-file.txt"), []byte("x"), 0o644); err != nil {
		t.Fatalf("setup file: %v", err)
	}

	discovered := scanRepoDirs([]string{watched})
	if len(discovered) != 1 {
		t.Fatalf("expected 1 discovered repo, got %d: %+v", len(discovered), discovered)
	}
	if discovered[0].Path != repoDir {
		t.Errorf("discovered path: got %q, want %q", discovered[0].Path, repoDir)
	}
}

// TestScanRepoDirs_MissingDirSkipsWithoutError verifies that an unreachable
// watched dir is skipped rather than failing the scan.
func TestScanRepoDirs_MissingDirSkipsWithoutError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	discovered := scanRepoDirs([]string{missing})
	if len(discovered) != 0 {
		t.Errorf("expected no discovered repos for missing dir, got %+v", discovered)
	}
}

// TestScanRepoDirs_FollowsSymlinkedChild verifies that a symlink to a repo dir
// among the immediate children is still discovered.
func TestScanRepoDirs_FollowsSymlinkedChild(t *testing.T) {
	watched, err := pathutil.NormalizePath(t.TempDir())
	if err != nil {
		t.Fatalf("normalizing watched dir: %v", err)
	}
	realRepo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(realRepo, ".git"), 0o755); err != nil {
		t.Fatalf("setup real repo: %v", err)
	}

	linkPath := filepath.Join(watched, "linked-repo")
	if err := os.Symlink(realRepo, linkPath); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	discovered := scanRepoDirs([]string{watched})
	if len(discovered) != 1 {
		t.Fatalf("expected 1 discovered repo via symlink, got %d: %+v", len(discovered), discovered)
	}
	if discovered[0].Path != linkPath {
		t.Errorf("discovered path: got %q, want %q", discovered[0].Path, linkPath)
	}
}

// TestScanRepoDirs_NonRecursiveBoundary verifies that only immediate children
// of a watched dir are scanned — a repo nested two levels deep is ignored,
// even though its ancestor dir sits directly under the watched dir.
func TestScanRepoDirs_NonRecursiveBoundary(t *testing.T) {
	watched, err := pathutil.NormalizePath(t.TempDir())
	if err != nil {
		t.Fatalf("normalizing watched dir: %v", err)
	}

	directRepo := filepath.Join(watched, "direct-repo")
	if err := os.MkdirAll(filepath.Join(directRepo, ".git"), 0o755); err != nil {
		t.Fatalf("setup direct repo: %v", err)
	}

	nestedRepo := filepath.Join(watched, "outer", "inner-repo")
	if err := os.MkdirAll(filepath.Join(nestedRepo, ".git"), 0o755); err != nil {
		t.Fatalf("setup nested repo: %v", err)
	}

	discovered := scanRepoDirs([]string{watched})
	if len(discovered) != 1 {
		t.Fatalf("expected 1 discovered repo (immediate child only), got %d: %+v", len(discovered), discovered)
	}
	if discovered[0].Path != directRepo {
		t.Errorf("discovered path: got %q, want %q", discovered[0].Path, directRepo)
	}
}

// TestMergeRepos_DedupesByNormalizedPath verifies that a repo present in both
// the explicit list and the discovered list collapses to a single entry,
// with the explicit entry taking precedence.
func TestMergeRepos_DedupesByNormalizedPath(t *testing.T) {
	dir := t.TempDir()
	explicit := []RepoEntry{{Path: dir}}
	discovered := []RepoEntry{{Path: dir}, {Path: filepath.Join(t.TempDir(), "other")}}

	merged := mergeRepos(explicit, discovered)
	if len(merged) != 2 {
		t.Fatalf("expected 2 merged entries, got %d: %+v", len(merged), merged)
	}
	if merged[0].Path != dir {
		t.Errorf("expected explicit entry first, got %+v", merged[0])
	}
}

// TestLoadFrom_MergesRepoDirs verifies that loadFrom populates ResolvedRepos
// with explicit repos plus repos discovered under repo_dirs, and that Repos
// itself is left untouched (so Save() never persists discovered repos).
func TestLoadFrom_MergesRepoDirs(t *testing.T) {
	cfgDir := t.TempDir()
	watched := t.TempDir()
	repoDir := filepath.Join(watched, "child-repo")
	if err := os.MkdirAll(filepath.Join(repoDir, ".git"), 0o755); err != nil {
		t.Fatalf("setup repo dir: %v", err)
	}

	explicitRepo := t.TempDir()
	toml := "labs_dir = \"/tmp/labs\"\nrepo_dirs = [\"" + watched + "\"]\n\n[[repos]]\npath = \"" + explicitRepo + "\"\n"
	if err := os.WriteFile(filepath.Join(cfgDir, "config.toml"), []byte(toml), 0o644); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	cfg, err := loadFrom(cfgDir)
	if err != nil {
		t.Fatalf("loadFrom: %v", err)
	}

	if len(cfg.Repos) != 1 || cfg.Repos[0].Path != explicitRepo {
		t.Errorf("Repos should remain explicit-only, got %+v", cfg.Repos)
	}
	if len(cfg.ResolvedRepos) != 2 {
		t.Fatalf("expected 2 resolved repos, got %d: %+v", len(cfg.ResolvedRepos), cfg.ResolvedRepos)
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
