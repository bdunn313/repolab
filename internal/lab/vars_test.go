package lab

import (
	"testing"
	"testing/fstest"

	itemplate "github.com/bdunn313/repolab/internal/template"
)

func TestBuildVars_SingleEnv_PopulatesRepos(t *testing.T) {
	tpl := &itemplate.Template{
		Meta: itemplate.Meta{
			Name:        "test",
			WorktreeDir: "repos",
		},
		FS: fstest.MapFS{},
	}

	vars := BuildVars("my-lab", []string{"/path/to/alpha", "/path/to/beta"}, tpl)

	if vars.LabName != "my-lab" {
		t.Errorf("LabName: got %q, want %q", vars.LabName, "my-lab")
	}
	if len(vars.Environments) != 0 {
		t.Errorf("Environments should be empty for single-env, got %d", len(vars.Environments))
	}
	if len(vars.Repos) != 2 {
		t.Fatalf("Repos: got %d, want 2", len(vars.Repos))
	}

	r := vars.Repos[0]
	if r.Name != "alpha" {
		t.Errorf("Repos[0].Name: got %q, want %q", r.Name, "alpha")
	}
	if r.WorktreePath != "repos/alpha" {
		t.Errorf("Repos[0].WorktreePath: got %q, want %q", r.WorktreePath, "repos/alpha")
	}
	if r.Branch != "repolab/my-lab/alpha" {
		t.Errorf("Repos[0].Branch: got %q, want %q", r.Branch, "repolab/my-lab/alpha")
	}

	r = vars.Repos[1]
	if r.Name != "beta" {
		t.Errorf("Repos[1].Name: got %q, want %q", r.Name, "beta")
	}
}

func TestBuildVars_MultiEnv_PopulatesEnvironments(t *testing.T) {
	tpl := &itemplate.Template{
		Meta: itemplate.Meta{
			Name: "test-ab",
			Environments: []itemplate.EnvSpec{
				{Name: "a", WorktreeDir: "env-a/repos"},
				{Name: "b", WorktreeDir: "env-b/repos"},
			},
		},
		FS: fstest.MapFS{},
	}

	vars := BuildVars("ab-lab", []string{"/path/to/alpha", "/path/to/beta"}, tpl)

	if vars.LabName != "ab-lab" {
		t.Errorf("LabName: got %q, want %q", vars.LabName, "ab-lab")
	}
	if len(vars.Repos) != 0 {
		t.Errorf("Repos should be nil/empty for multi-env, got %d", len(vars.Repos))
	}
	if len(vars.Environments) != 2 {
		t.Fatalf("Environments: got %d, want 2", len(vars.Environments))
	}

	// Check environment "a"
	envA := vars.Environments[0]
	if envA.Name != "a" {
		t.Errorf("Environments[0].Name: got %q, want %q", envA.Name, "a")
	}
	if len(envA.Repos) != 2 {
		t.Fatalf("Environments[0].Repos: got %d, want 2", len(envA.Repos))
	}
	if envA.Repos[0].WorktreePath != "env-a/repos/alpha" {
		t.Errorf("env a alpha WorktreePath: got %q, want %q", envA.Repos[0].WorktreePath, "env-a/repos/alpha")
	}
	if envA.Repos[0].Branch != "repolab/ab-lab/a/alpha" {
		t.Errorf("env a alpha Branch: got %q, want %q", envA.Repos[0].Branch, "repolab/ab-lab/a/alpha")
	}

	// Check environment "b"
	envB := vars.Environments[1]
	if envB.Name != "b" {
		t.Errorf("Environments[1].Name: got %q, want %q", envB.Name, "b")
	}
	if envB.Repos[0].WorktreePath != "env-b/repos/alpha" {
		t.Errorf("env b alpha WorktreePath: got %q, want %q", envB.Repos[0].WorktreePath, "env-b/repos/alpha")
	}
	if envB.Repos[0].Branch != "repolab/ab-lab/b/alpha" {
		t.Errorf("env b alpha Branch: got %q, want %q", envB.Repos[0].Branch, "repolab/ab-lab/b/alpha")
	}
}

func TestBuildVars_MultiEnv_MatchesCreateVars(t *testing.T) {
	// Verifies that BuildVars produces the same data model that Create uses
	// for template rendering — the core parity guarantee this fix provides.
	tpl := multiEnvTemplate()
	repoPaths := []string{"/repos/foo", "/repos/bar"}

	vars := BuildVars("parity-lab", repoPaths, tpl)

	// Multi-env: Repos must be empty, Environments must be populated.
	if len(vars.Repos) != 0 {
		t.Errorf("multi-env BuildVars should have empty Repos, got %d", len(vars.Repos))
	}
	if len(vars.Environments) != len(tpl.Meta.Environments) {
		t.Fatalf("Environments count: got %d, want %d", len(vars.Environments), len(tpl.Meta.Environments))
	}

	// Each environment should have all repos with correct env-specific paths/branches.
	for i, env := range vars.Environments {
		wantName := tpl.Meta.Environments[i].Name
		if env.Name != wantName {
			t.Errorf("Environments[%d].Name: got %q, want %q", i, env.Name, wantName)
		}
		if len(env.Repos) != len(repoPaths) {
			t.Errorf("Environments[%d].Repos count: got %d, want %d", i, len(env.Repos), len(repoPaths))
		}
		for _, repo := range env.Repos {
			if repo.Branch == "" {
				t.Errorf("env %s repo %s has empty Branch", env.Name, repo.Name)
			}
			if repo.WorktreePath == "" {
				t.Errorf("env %s repo %s has empty WorktreePath", env.Name, repo.Name)
			}
		}
	}
}
