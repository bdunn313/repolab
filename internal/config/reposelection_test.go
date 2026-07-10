package config

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// reposelection_test.go guards against the bug class behind B3/B5: a cmd/
// call site that lists or selects repos for actual use (lab create,
// add-repo, config show) reads the raw cfg.Repos field instead of
// cfg.ResolvedRepos, silently dropping any repo_dirs-discovered repos.
//
// A small set of call sites intentionally manage explicit registration
// itself (adding/removing entries from [[repos]]), where cfg.Repos is the
// correct, intended field. Those are exempted below.

var reposelectionExempt = map[string]bool{
	"init.go":               true, // first-run explicit registration flow
	"config/repo/add.go":    true, // registers an explicit entry; dedups against explicit list
	"config/repo/remove.go": true, // can only unregister explicit entries, not discovered ones
}

var rawCfgRepos = regexp.MustCompile(`\bcfg\.Repos\b`)

// TestV15_CmdRepoSelectionUsesResolvedRepos statically scans cmd/**/*.go
// (excluding tests and the exempted registration-management files above) for
// raw cfg.Repos field access. Any match means a repo-selection/listing call
// site would miss repo_dirs-discovered repos — see V15.
func TestV15_CmdRepoSelectionUsesResolvedRepos(t *testing.T) {
	root := findRepoRoot(t)
	cmdDir := filepath.Join(root, "cmd")

	err := filepath.WalkDir(cmdDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		if strings.HasSuffix(path, "_test.go") {
			return nil
		}

		rel, err := filepath.Rel(cmdDir, path)
		if err != nil {
			return err
		}
		if reposelectionExempt[filepath.ToSlash(rel)] {
			return nil
		}

		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		if rawCfgRepos.Match(contents) {
			t.Errorf("cmd/%s reads raw cfg.Repos — repo_dirs-discovered repos won't surface here; use cfg.ResolvedRepos (or add to reposelectionExempt if this call site genuinely manages explicit registration only)", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking cmd/: %v", err)
	}
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find repo root (no go.mod found)")
		}
		dir = parent
	}
}
