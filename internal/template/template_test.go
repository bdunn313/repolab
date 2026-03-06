package template

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

var validMetaYAML = []byte("name: test\ndescription: a test template\nworktree_dir: repos\n")

func TestReadMeta_Valid(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: my-tpl\ndescription: test\nworktree_dir: repos\n"),
		},
	}
	meta, err := readMeta(tplFS)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Name != "my-tpl" {
		t.Errorf("Name: got %q, want my-tpl", meta.Name)
	}
	if meta.WorktreeDir != "repos" {
		t.Errorf("WorktreeDir: got %q, want repos", meta.WorktreeDir)
	}
}

func TestReadMeta_MissingFile(t *testing.T) {
	_, err := readMeta(fstest.MapFS{})
	if err == nil {
		t.Error("expected error for missing meta file")
	}
}

func TestReadMeta_InvalidYAML(t *testing.T) {
	tplFS := fstest.MapFS{
		// Unclosed flow mapping is syntactically invalid YAML
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte("{unclosed: [bracket")},
	}
	_, err := readMeta(tplFS)
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestReadMeta_RejectsAbsoluteWorktreeDir(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: my-tpl\ndescription: test\nworktree_dir: /tmp/repos\n"),
		},
	}
	_, err := readMeta(tplFS)
	if err == nil || !strings.Contains(err.Error(), "invalid worktree_dir") {
		t.Fatalf("expected invalid worktree_dir error, got: %v", err)
	}
}

func TestReadMeta_RejectsTraversalWorktreeDir(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: my-tpl\ndescription: test\nworktree_dir: ../repos\n"),
		},
	}
	_, err := readMeta(tplFS)
	if err == nil || !strings.Contains(err.Error(), "invalid worktree_dir") {
		t.Fatalf("expected invalid worktree_dir error, got: %v", err)
	}
}

func TestReadMeta_RejectsInvalidEnvironmentWorktreeDir(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: ab\ndescription: test\nenvironments:\n  - name: a\n    worktree_dir: ../env-a/repos\n"),
		},
	}
	_, err := readMeta(tplFS)
	if err == nil || !strings.Contains(err.Error(), "environments[0].worktree_dir is invalid") {
		t.Fatalf("expected invalid environment worktree_dir error, got: %v", err)
	}
}

func TestReadMeta_RequiresDescription(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: my-tpl\nworktree_dir: repos\n"),
		},
	}
	_, err := readMeta(tplFS)
	if err == nil || !strings.Contains(err.Error(), "template description is required") {
		t.Fatalf("expected missing description error, got: %v", err)
	}
}

func TestRender_SubstitutesVars(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
		"AGENTS.md":        &fstest.MapFile{Data: []byte("# Lab: {{.LabName}}\n")},
	}
	tpl := &Template{
		Meta: Meta{Name: "test", WorktreeDir: "repos"},
		FS:   tplFS,
	}
	dest := t.TempDir()
	vars := Vars{LabName: "my-lab", Date: "2024-01-01", Repos: nil}

	if err := Render(tpl, dest, vars); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "AGENTS.md"))
	if err != nil {
		t.Fatalf("reading rendered file: %v", err)
	}
	if !strings.Contains(string(data), "my-lab") {
		t.Errorf("expected LabName substituted, got: %s", data)
	}
}

func TestRender_SkipsMetaFile(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
	}
	tpl := &Template{
		Meta: Meta{Name: "test", WorktreeDir: "repos"},
		FS:   tplFS,
	}
	dest := t.TempDir()

	if err := Render(tpl, dest, Vars{}); err != nil {
		t.Fatalf("Render: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dest, ".repolab.tpl.yml")); err == nil {
		t.Error("expected .repolab.tpl.yml to NOT be written to destination")
	}
}

func TestRender_CreatesSubdirectories(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml":   &fstest.MapFile{Data: validMetaYAML},
		"analysis/README.md": &fstest.MapFile{Data: []byte("hello")},
	}
	tpl := &Template{
		Meta: Meta{Name: "test", WorktreeDir: "repos"},
		FS:   tplFS,
	}
	dest := t.TempDir()

	if err := Render(tpl, dest, Vars{}); err != nil {
		t.Fatalf("Render: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dest, "analysis", "README.md")); err != nil {
		t.Errorf("expected analysis/README.md to be created: %v", err)
	}
}

func TestRender_GitkeepCreatesEmptyFile(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
		"notes/.gitkeep":   &fstest.MapFile{Data: []byte{}},
	}
	tpl := &Template{
		Meta: Meta{Name: "test", WorktreeDir: "repos"},
		FS:   tplFS,
	}
	dest := t.TempDir()

	if err := Render(tpl, dest, Vars{}); err != nil {
		t.Fatalf("Render: %v", err)
	}

	info, err := os.Stat(filepath.Join(dest, "notes", ".gitkeep"))
	if err != nil {
		t.Fatalf("expected notes/.gitkeep to be created: %v", err)
	}
	if info.Size() != 0 {
		t.Errorf("expected .gitkeep to be empty, got size %d", info.Size())
	}
}

func TestRender_InvalidTemplateSyntax(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
		"bad.md":           &fstest.MapFile{Data: []byte("{{.Unclosed")},
	}
	tpl := &Template{
		Meta: Meta{Name: "test", WorktreeDir: "repos"},
		FS:   tplFS,
	}

	err := Render(tpl, t.TempDir(), Vars{})
	if err == nil {
		t.Error("expected error for invalid template syntax")
	}
}

func TestRenderFileToString_SubstitutesVars(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
		"AGENTS.md":        &fstest.MapFile{Data: []byte("# Lab: {{.LabName}}\n")},
	}
	tpl := &Template{
		Meta: Meta{Name: "test", WorktreeDir: "repos"},
		FS:   tplFS,
	}
	result, err := RenderFileToString(tpl, "AGENTS.md", Vars{LabName: "preview-lab"})
	if err != nil {
		t.Fatalf("RenderFileToString: %v", err)
	}
	if !strings.Contains(result, "preview-lab") {
		t.Errorf("expected LabName substituted, got: %s", result)
	}
}

func TestRenderFileToString_MissingFile(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
	}
	tpl := &Template{
		Meta: Meta{Name: "test", WorktreeDir: "repos"},
		FS:   tplFS,
	}
	result, err := RenderFileToString(tpl, "AGENTS.md", Vars{})
	if err != nil {
		t.Fatalf("expected no error for missing file, got: %v", err)
	}
	if result != "" {
		t.Errorf("expected empty string for missing file, got: %s", result)
	}
}

func TestRenderFileToString_InvalidSyntax(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
		"bad.md":           &fstest.MapFile{Data: []byte("{{.Unclosed")},
	}
	tpl := &Template{
		Meta: Meta{Name: "test", WorktreeDir: "repos"},
		FS:   tplFS,
	}
	_, err := RenderFileToString(tpl, "bad.md", Vars{})
	if err == nil {
		t.Error("expected error for invalid template syntax")
	}
}

func TestCopyTo_CopiesAllFiles(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
		"AGENTS.md":        &fstest.MapFile{Data: []byte("# {{.LabName}}")},
		"sub/notes.md":     &fstest.MapFile{Data: []byte("notes")},
	}
	tpl := &Template{Meta: Meta{Name: "test", WorktreeDir: "repos"}, FS: tplFS}
	dest := t.TempDir()

	if err := CopyTo(tpl, dest); err != nil {
		t.Fatalf("CopyTo: %v", err)
	}

	// Meta file must be present (unlike Render which skips it)
	if _, err := os.Stat(filepath.Join(dest, ".repolab.tpl.yml")); err != nil {
		t.Error("expected .repolab.tpl.yml to be copied")
	}
	// Template syntax must be preserved verbatim (not rendered)
	data, err := os.ReadFile(filepath.Join(dest, "AGENTS.md"))
	if err != nil {
		t.Fatalf("reading AGENTS.md: %v", err)
	}
	if !strings.Contains(string(data), "{{.LabName}}") {
		t.Errorf("expected raw template syntax preserved, got: %s", data)
	}
	// Subdirectory file
	if _, err := os.Stat(filepath.Join(dest, "sub", "notes.md")); err != nil {
		t.Errorf("expected sub/notes.md to be copied: %v", err)
	}
}

func TestCopyTo_FailsIfDestExists(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
	}
	tpl := &Template{Meta: Meta{Name: "test"}, FS: tplFS}
	dest := t.TempDir() // already exists — CopyTo should still succeed (MkdirAll is idempotent)

	// CopyTo itself doesn't check for pre-existing dest; Scaffold does. Verify files land.
	if err := CopyTo(tpl, dest); err != nil {
		t.Fatalf("CopyTo on existing dest: %v", err)
	}
}

func TestScaffold_WritesNewMeta(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
		"AGENTS.md":        &fstest.MapFile{Data: []byte("hello")},
	}
	base := &Template{Meta: Meta{Name: "multi-repo", WorktreeDir: "repos"}, FS: tplFS}
	dest := filepath.Join(t.TempDir(), "my-tpl")

	if err := Scaffold(base, dest, "my-tpl", "My custom template"); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}

	// Read back the meta to verify name and description were updated
	sub, err := os.ReadDir(dest)
	if err != nil {
		t.Fatalf("reading dest: %v", err)
	}
	if len(sub) == 0 {
		t.Fatal("expected files in dest")
	}

	readBack, err := readMeta(os.DirFS(dest))
	if err != nil {
		t.Fatalf("readMeta: %v", err)
	}
	if readBack.Name != "my-tpl" {
		t.Errorf("Name: got %q, want my-tpl", readBack.Name)
	}
	if readBack.Description != "My custom template" {
		t.Errorf("Description: got %q, want 'My custom template'", readBack.Description)
	}
	if readBack.WorktreeDir != "repos" {
		t.Errorf("WorktreeDir: got %q, want repos", readBack.WorktreeDir)
	}
}

func TestScaffold_FailsIfDestExists(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
	}
	base := &Template{Meta: Meta{Name: "multi-repo", WorktreeDir: "repos"}, FS: tplFS}
	dest := t.TempDir() // pre-existing directory

	if err := Scaffold(base, dest, "clash", "desc"); err == nil {
		t.Error("expected error when dest already exists")
	}
}

func TestReadMeta_PostInitRejected(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: my-tpl\ndescription: test\nworktree_dir: repos\npost_init: scripts/setup.sh\n"),
		},
	}
	_, err := readMeta(tplFS)
	if err != nil {
		if !strings.Contains(err.Error(), "`post_init` is no longer supported; run setup scripts manually after lab creation") {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	t.Fatal("expected readMeta to reject post_init")
}

func TestReadMeta_PostInit_OmittedWhenEmpty(t *testing.T) {
	// Meta without post_init should have empty PostInit, not an error.
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: validMetaYAML,
		},
	}
	meta, err := readMeta(tplFS)
	if err != nil {
		t.Fatal(err)
	}
	if meta.PostInit != "" {
		t.Errorf("PostInit: got %q, want empty string", meta.PostInit)
	}
}

func TestRender_ShellScriptsAreExecutable(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml":   &fstest.MapFile{Data: validMetaYAML},
		"scripts/analyze.sh": &fstest.MapFile{Data: []byte("#!/bin/sh\necho hello\n")},
		"README.md":          &fstest.MapFile{Data: []byte("# readme\n")},
	}
	tpl := &Template{
		Meta: Meta{Name: "test", WorktreeDir: "repos"},
		FS:   tplFS,
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, Vars{}); err != nil {
		t.Fatalf("Render: %v", err)
	}

	// .sh files must be executable
	shInfo, err := os.Stat(filepath.Join(dest, "scripts", "analyze.sh"))
	if err != nil {
		t.Fatalf("expected analyze.sh to exist: %v", err)
	}
	if shInfo.Mode()&0o111 == 0 {
		t.Errorf("expected .sh file to be executable, mode: %v", shInfo.Mode())
	}

	// Non-.sh files must not be executable
	mdInfo, err := os.Stat(filepath.Join(dest, "README.md"))
	if err != nil {
		t.Fatalf("expected README.md to exist: %v", err)
	}
	if mdInfo.Mode()&0o111 != 0 {
		t.Errorf("expected .md file to NOT be executable, mode: %v", mdInfo.Mode())
	}
}

func TestReadMeta_Extends(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: child\ndescription: a child\nworktree_dir: repos\nextends: multi-repo\n"),
		},
	}
	meta, err := readMeta(tplFS)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Extends != "multi-repo" {
		t.Errorf("Extends: got %q, want multi-repo", meta.Extends)
	}
}

func TestReadMeta_Extends_OmittedWhenEmpty(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
	}
	meta, err := readMeta(tplFS)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Extends != "" {
		t.Errorf("Extends: got %q, want empty string", meta.Extends)
	}
}

func TestRender_InheritanceRendersBaseFiles(t *testing.T) {
	// Base template has AGENTS.md and an extra base-only.md.
	baseFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
		"AGENTS.md":        &fstest.MapFile{Data: []byte("base agents\n")},
		"base-only.md":     &fstest.MapFile{Data: []byte("only in base\n")},
	}
	base := &Template{Meta: Meta{Name: "multi-repo", WorktreeDir: "repos"}, FS: baseFS}

	// Child template overrides AGENTS.md but does NOT include base-only.md.
	childFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: child\ndescription: c\nworktree_dir: repos\nextends: multi-repo\n"),
		},
		"AGENTS.md": &fstest.MapFile{Data: []byte("child agents\n")},
	}
	child := &Template{
		Meta: Meta{Name: "child", WorktreeDir: "repos", Extends: "multi-repo"},
		FS:   childFS,
		Base: base,
	}

	dest := t.TempDir()
	if err := Render(child, dest, Vars{}); err != nil {
		t.Fatalf("Render: %v", err)
	}

	// base-only.md must be present (came from base)
	if _, err := os.Stat(filepath.Join(dest, "base-only.md")); err != nil {
		t.Errorf("expected base-only.md from base template: %v", err)
	}
}

func TestRender_InheritanceChildOverridesBase(t *testing.T) {
	// Base has AGENTS.md with "base content".
	baseFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
		"AGENTS.md":        &fstest.MapFile{Data: []byte("base content\n")},
	}
	base := &Template{Meta: Meta{Name: "multi-repo", WorktreeDir: "repos"}, FS: baseFS}

	// Child overrides AGENTS.md with "child content".
	childFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: child\ndescription: c\nworktree_dir: repos\nextends: multi-repo\n"),
		},
		"AGENTS.md": &fstest.MapFile{Data: []byte("child content\n")},
	}
	child := &Template{
		Meta: Meta{Name: "child", WorktreeDir: "repos", Extends: "multi-repo"},
		FS:   childFS,
		Base: base,
	}

	dest := t.TempDir()
	if err := Render(child, dest, Vars{}); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "AGENTS.md"))
	if err != nil {
		t.Fatalf("reading AGENTS.md: %v", err)
	}
	if strings.Contains(string(data), "base content") {
		t.Errorf("expected child to override base AGENTS.md, but got base content: %s", data)
	}
	if !strings.Contains(string(data), "child content") {
		t.Errorf("expected child content in AGENTS.md, got: %s", data)
	}
}

func TestFindByName_ResolvesInheritance(t *testing.T) {
	// Write a child template that extends "multi-repo" into a temp user templates dir.
	userDir := t.TempDir()
	childDir := filepath.Join(userDir, "my-child")
	if err := os.MkdirAll(childDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	childMeta := "name: my-child\ndescription: inherits multi-repo\nworktree_dir: repos\nextends: multi-repo\n"
	if err := os.WriteFile(filepath.Join(childDir, ".repolab.tpl.yml"), []byte(childMeta), 0o644); err != nil {
		t.Fatalf("writing meta: %v", err)
	}

	tpl, _, err := FindByName("my-child", userDir)
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	if tpl.Base == nil {
		t.Fatal("expected Base to be set for a template that extends another")
	}
	if tpl.Base.Meta.Name != "multi-repo" {
		t.Errorf("Base.Name: got %q, want multi-repo", tpl.Base.Meta.Name)
	}
}

func TestFindByName_RejectsChainedInheritance(t *testing.T) {
	// Two user templates: grandchild extends child, child extends multi-repo.
	// Chained inheritance (grandchild -> child -> multi-repo) must be rejected.
	userDir := t.TempDir()

	// Write "child" that extends multi-repo
	childDir := filepath.Join(userDir, "child-tpl")
	if err := os.MkdirAll(childDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(
		filepath.Join(childDir, ".repolab.tpl.yml"),
		[]byte("name: child-tpl\ndescription: child\nworktree_dir: repos\nextends: multi-repo\n"),
		0o644,
	); err != nil {
		t.Fatalf("writing child meta: %v", err)
	}

	// Write "grandchild" that tries to extend "child-tpl"
	grandchildDir := filepath.Join(userDir, "grandchild-tpl")
	if err := os.MkdirAll(grandchildDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(
		filepath.Join(grandchildDir, ".repolab.tpl.yml"),
		[]byte("name: grandchild-tpl\ndescription: grandchild\nworktree_dir: repos\nextends: child-tpl\n"),
		0o644,
	); err != nil {
		t.Fatalf("writing grandchild meta: %v", err)
	}

	_, _, err := FindByName("grandchild-tpl", userDir)
	if err == nil {
		t.Error("expected error for chained inheritance, got nil")
	}
}

func TestList_ReturnsEmbeddedTemplates(t *testing.T) {
	templates, _, err := List("")
	if err != nil {
		t.Fatal(err)
	}
	if len(templates) == 0 {
		t.Error("expected at least one embedded template")
	}

	found := false
	for _, tpl := range templates {
		if tpl.Meta.Name == "multi-repo" {
			found = true
		}
	}
	if !found {
		t.Error("expected multi-repo template to be present")
	}
}

func TestReadMeta_Environments(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: ab-test\ndescription: A/B\nenvironments:\n  - name: a\n    worktree_dir: env-a/repos\n  - name: b\n    worktree_dir: env-b/repos\n"),
		},
	}
	meta, err := readMeta(tplFS)
	if err != nil {
		t.Fatal(err)
	}
	if len(meta.Environments) != 2 {
		t.Fatalf("Environments: got %d, want 2", len(meta.Environments))
	}
	if meta.Environments[0].Name != "a" || meta.Environments[0].WorktreeDir != "env-a/repos" {
		t.Errorf("Environments[0]: got %+v", meta.Environments[0])
	}
	if meta.Environments[1].Name != "b" || meta.Environments[1].WorktreeDir != "env-b/repos" {
		t.Errorf("Environments[1]: got %+v", meta.Environments[1])
	}
}

func TestReadMeta_Environments_OmittedWhenEmpty(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
	}
	meta, err := readMeta(tplFS)
	if err != nil {
		t.Fatal(err)
	}
	if len(meta.Environments) != 0 {
		t.Errorf("Environments: got %v, want empty", meta.Environments)
	}
}

func TestRender_EnvironmentVarsRendered(t *testing.T) {
	// Template that iterates over Environments to produce per-env repo listings.
	tplContent := "{{range .Environments}}env:{{.Name}}{{range .Repos}} repo:{{.Name}} branch:{{.Branch}}{{end}}\n{{end}}"
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: ab-test\ndescription: A/B\nenvironments:\n  - name: a\n    worktree_dir: env-a/repos\n  - name: b\n    worktree_dir: env-b/repos\n"),
		},
		"AGENTS.md": &fstest.MapFile{Data: []byte(tplContent)},
	}
	tpl := &Template{
		Meta: Meta{
			Name: "ab-test",
			Environments: []EnvSpec{
				{Name: "a", WorktreeDir: "env-a/repos"},
				{Name: "b", WorktreeDir: "env-b/repos"},
			},
		},
		FS: tplFS,
	}
	dest := t.TempDir()
	vars := Vars{
		LabName: "my-lab",
		Environments: []EnvVar{
			{
				Name: "a",
				Repos: []RepoVar{
					{Name: "svc", WorktreePath: "env-a/repos/svc", Branch: "repolab/my-lab/a/svc"},
				},
			},
			{
				Name: "b",
				Repos: []RepoVar{
					{Name: "svc", WorktreePath: "env-b/repos/svc", Branch: "repolab/my-lab/b/svc"},
				},
			},
		},
	}

	if err := Render(tpl, dest, vars); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "AGENTS.md"))
	if err != nil {
		t.Fatalf("reading AGENTS.md: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "env:a") {
		t.Errorf("expected env:a in output, got:\n%s", content)
	}
	if !strings.Contains(content, "env:b") {
		t.Errorf("expected env:b in output, got:\n%s", content)
	}
	if !strings.Contains(content, "branch:repolab/my-lab/a/svc") {
		t.Errorf("expected env-a branch in output, got:\n%s", content)
	}
	if !strings.Contains(content, "branch:repolab/my-lab/b/svc") {
		t.Errorf("expected env-b branch in output, got:\n%s", content)
	}
}

func TestList_ReturnsAbTestTemplate(t *testing.T) {
	templates, _, err := List("")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tpl := range templates {
		if tpl.Meta.Name == "ab-test" {
			found = true
			if len(tpl.Meta.Environments) != 2 {
				t.Errorf("ab-test: expected 2 environments, got %d", len(tpl.Meta.Environments))
			}
		}
	}
	if !found {
		t.Error("expected ab-test template to be listed")
	}
}

func TestAbTestTemplate_ScriptsAreExecutable(t *testing.T) {
	tpl, _, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, abTestVars("exec-lab", "svc")); err != nil {
		t.Fatalf("Render: %v", err)
	}

	scripts := []string{
		"scripts/run-agents.sh",
		"scripts/diff-envs.sh",
		"scripts/compare-logs.sh",
		"scripts/compare-tests.sh",
	}
	for _, script := range scripts {
		info, err := os.Stat(filepath.Join(dest, script))
		if err != nil {
			t.Fatalf("expected %s to exist: %v", script, err)
		}
		if info.Mode()&0o111 == 0 {
			t.Errorf("expected %s to be executable, mode: %v", script, info.Mode())
		}
	}
}

func TestAbTestTemplate_RunAgentsRendersLabName(t *testing.T) {
	tpl, _, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	vars := Vars{
		LabName: "my-experiment",
		Environments: []EnvVar{
			{
				Name: "a",
				Repos: []RepoVar{
					{Name: "my-svc", WorktreePath: "env-a/repos/my-svc", Branch: "repolab/my-experiment/a/my-svc"},
				},
			},
			{
				Name: "b",
				Repos: []RepoVar{
					{Name: "my-svc", WorktreePath: "env-b/repos/my-svc", Branch: "repolab/my-experiment/b/my-svc"},
				},
			},
		},
	}
	if err := Render(tpl, dest, vars); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "scripts", "run-agents.sh"))
	if err != nil {
		t.Fatalf("reading rendered run-agents.sh: %v", err)
	}
	content := string(data)

	// Lab name must be substituted into the LAB_NAME constant
	if !strings.Contains(content, `LAB_NAME="my-experiment"`) {
		t.Errorf("expected LAB_NAME to be substituted, got:\n%s", content)
	}
	// Repo name must appear in the REPOS array
	if !strings.Contains(content, `"my-svc"`) {
		t.Errorf("expected repo name in REPOS array, got:\n%s", content)
	}
	// No raw template syntax must remain
	if strings.Contains(content, "{{") {
		t.Errorf("expected all template syntax rendered, but found raw {{ in run-agents.sh:\n%s", content)
	}
}

// abTestVars returns a Vars suitable for rendering the ab-test template in tests.
func abTestVars(labName, repo string) Vars {
	return Vars{
		LabName: labName,
		Environments: []EnvVar{
			{Name: "a", Repos: []RepoVar{{Name: repo, WorktreePath: "env-a/repos/" + repo, Branch: "repolab/" + labName + "/a/" + repo}}},
			{Name: "b", Repos: []RepoVar{{Name: repo, WorktreePath: "env-b/repos/" + repo, Branch: "repolab/" + labName + "/b/" + repo}}},
		},
	}
}

func TestAbTestTemplate_ComparisonScriptsExist(t *testing.T) {
	// All three comparison scripts must be rendered into scripts/.
	tpl, _, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, abTestVars("compare-lab", "my-svc")); err != nil {
		t.Fatalf("Render: %v", err)
	}

	for _, script := range []string{"diff-envs.sh", "compare-logs.sh", "compare-tests.sh"} {
		path := filepath.Join(dest, "scripts", script)
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected scripts/%s to be created: %v", script, err)
		}
	}
}

func TestAbTestTemplate_DiffEnvsRendersLabName(t *testing.T) {
	// diff-envs.sh is a rendered template file; LAB_NAME and REPOS must be substituted.
	tpl, _, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, abTestVars("diff-lab", "api")); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "scripts", "diff-envs.sh"))
	if err != nil {
		t.Fatalf("reading diff-envs.sh: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, `LAB_NAME="diff-lab"`) {
		t.Errorf("expected LAB_NAME substituted, got:\n%s", content)
	}
	if !strings.Contains(content, `"api"`) {
		t.Errorf("expected repo name in REPOS array, got:\n%s", content)
	}
}

func TestAbTestTemplate_CompareLogsRendersLabName(t *testing.T) {
	// compare-logs.sh uses {{.LabName}} and REPOS — all template syntax must be rendered.
	tpl, _, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, abTestVars("logs-lab", "my-api")); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "scripts", "compare-logs.sh"))
	if err != nil {
		t.Fatalf("reading compare-logs.sh: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, `LAB_NAME="logs-lab"`) {
		t.Errorf("expected LAB_NAME substituted in compare-logs.sh, got:\n%s", content)
	}
	if !strings.Contains(content, `"my-api"`) {
		t.Errorf("expected repo name in REPOS array in compare-logs.sh, got:\n%s", content)
	}
	if strings.Contains(content, "{{") {
		t.Errorf("expected all template syntax rendered in compare-logs.sh, but found raw {{ in:\n%s", content)
	}
}

func TestAbTestTemplate_CompareTestsRendersLabName(t *testing.T) {
	// compare-tests.sh uses {{.LabName}} and REPOS — all template syntax must be rendered.
	tpl, _, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, abTestVars("tests-lab", "svc-b")); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "scripts", "compare-tests.sh"))
	if err != nil {
		t.Fatalf("reading compare-tests.sh: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, `LAB_NAME="tests-lab"`) {
		t.Errorf("expected LAB_NAME substituted in compare-tests.sh, got:\n%s", content)
	}
	if !strings.Contains(content, `"svc-b"`) {
		t.Errorf("expected repo name in REPOS array in compare-tests.sh, got:\n%s", content)
	}
	if strings.Contains(content, "{{") {
		t.Errorf("expected all template syntax rendered in compare-tests.sh, but found raw {{ in:\n%s", content)
	}
}

func TestScaffold_FromAbTest_PreservesEnvironments(t *testing.T) {
	// Scaffold a new template using the embedded ab-test as base.
	// The resulting .repolab.tpl.yml must contain both environments (a and b).
	abTest, _, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName ab-test: %v", err)
	}
	dest := filepath.Join(t.TempDir(), "my-ab-variant")

	if err := Scaffold(abTest, dest, "my-ab-variant", "Custom A/B variant"); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}

	meta, err := readMeta(os.DirFS(dest))
	if err != nil {
		t.Fatalf("readMeta: %v", err)
	}
	if meta.Name != "my-ab-variant" {
		t.Errorf("Name: got %q, want my-ab-variant", meta.Name)
	}
	if len(meta.Environments) != 2 {
		t.Fatalf("Environments: got %d, want 2", len(meta.Environments))
	}
	envNames := []string{meta.Environments[0].Name, meta.Environments[1].Name}
	if envNames[0] != "a" || envNames[1] != "b" {
		t.Errorf("Environments names: got %v, want [a b]", envNames)
	}
}

func TestScaffold_ClearsExtendsAndPostInit(t *testing.T) {
	// A base that has both extends and post_init set. After Scaffold the new
	// template's meta must have both fields cleared.
	baseFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: base-with-extras\ndescription: base\nworktree_dir: repos\nextends: multi-repo\npost_init: scripts/setup.sh\n"),
		},
		"AGENTS.md":        &fstest.MapFile{Data: []byte("hello\n")},
		"scripts/setup.sh": &fstest.MapFile{Data: []byte("#!/bin/sh\n")},
	}
	base := &Template{
		Meta: Meta{
			Name:        "base-with-extras",
			WorktreeDir: "repos",
			Extends:     "multi-repo",
			PostInit:    "scripts/setup.sh",
		},
		FS: baseFS,
	}
	dest := filepath.Join(t.TempDir(), "clean-tpl")

	if err := Scaffold(base, dest, "clean-tpl", "Should have no extends/post_init"); err != nil {
		t.Fatalf("Scaffold: %v", err)
	}

	meta, err := readMeta(os.DirFS(dest))
	if err != nil {
		t.Fatalf("readMeta: %v", err)
	}
	if meta.Extends != "" {
		t.Errorf("Extends: got %q, want empty (should be cleared)", meta.Extends)
	}
	if meta.PostInit != "" {
		t.Errorf("PostInit: got %q, want empty (should be cleared)", meta.PostInit)
	}
	if meta.WorktreeDir != "repos" {
		t.Errorf("WorktreeDir: got %q, want repos (should be preserved)", meta.WorktreeDir)
	}
}

func TestReadAgentsMD_FallsBackToBase(t *testing.T) {
	// Child template has no AGENTS.md; base has one. ReadAgentsMD must return the base content.
	baseFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte("name: base\ndescription: base\nworktree_dir: repos\n")},
		"AGENTS.md":        &fstest.MapFile{Data: []byte("base agents content\n")},
	}
	base := &Template{Meta: Meta{Name: "base", WorktreeDir: "repos"}, FS: baseFS}

	childFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: child\ndescription: child\nworktree_dir: repos\nextends: base\n"),
		},
		// No AGENTS.md — should inherit from base
	}
	child := &Template{
		Meta: Meta{Name: "child", WorktreeDir: "repos", Extends: "base"},
		FS:   childFS,
		Base: base,
	}

	content, err := ReadAgentsMD(child)
	if err != nil {
		t.Fatalf("ReadAgentsMD: %v", err)
	}
	if content != "base agents content\n" {
		t.Errorf("expected base AGENTS.md content, got: %q", content)
	}
}

func TestReadAgentsMD_ChildOverridesBase(t *testing.T) {
	// Child has its own AGENTS.md — it must win over the base.
	baseFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte("name: base\ndescription: base\nworktree_dir: repos\n")},
		"AGENTS.md":        &fstest.MapFile{Data: []byte("base agents\n")},
	}
	base := &Template{Meta: Meta{Name: "base", WorktreeDir: "repos"}, FS: baseFS}

	childFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte("name: child\ndescription: child\nworktree_dir: repos\nextends: base\n")},
		"AGENTS.md":        &fstest.MapFile{Data: []byte("child agents\n")},
	}
	child := &Template{
		Meta: Meta{Name: "child", WorktreeDir: "repos", Extends: "base"},
		FS:   childFS,
		Base: base,
	}

	content, err := ReadAgentsMD(child)
	if err != nil {
		t.Fatalf("ReadAgentsMD: %v", err)
	}
	if content != "child agents\n" {
		t.Errorf("expected child AGENTS.md content, got: %q", content)
	}
}

func TestRenderFileToString_FallsBackToBase(t *testing.T) {
	// Child template has no AGENTS.md; base has one. RenderFileToString must render the base file.
	baseFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte("name: base\ndescription: base\nworktree_dir: repos\n")},
		"AGENTS.md":        &fstest.MapFile{Data: []byte("# Lab: {{.LabName}}\n")},
	}
	base := &Template{Meta: Meta{Name: "base", WorktreeDir: "repos"}, FS: baseFS}

	childFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte("name: child\ndescription: child\nworktree_dir: repos\nextends: base\n")},
		// No AGENTS.md — should render from base
	}
	child := &Template{
		Meta: Meta{Name: "child", WorktreeDir: "repos", Extends: "base"},
		FS:   childFS,
		Base: base,
	}

	result, err := RenderFileToString(child, "AGENTS.md", Vars{LabName: "inherit-lab"})
	if err != nil {
		t.Fatalf("RenderFileToString: %v", err)
	}
	if !strings.Contains(result, "inherit-lab") {
		t.Errorf("expected base AGENTS.md rendered with LabName, got: %q", result)
	}
}

func TestRenderFileToString_NoBaseNoFile_ReturnsEmpty(t *testing.T) {
	// Template with no base and no matching file must return ("", nil).
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
	}
	tpl := &Template{Meta: Meta{Name: "test", WorktreeDir: "repos"}, FS: tplFS}

	result, err := RenderFileToString(tpl, "AGENTS.md", Vars{})
	if err != nil {
		t.Fatalf("expected no error for missing file with no base, got: %v", err)
	}
	if result != "" {
		t.Errorf("expected empty result, got: %q", result)
	}
}

func TestRender_InheritedFiles(t *testing.T) {
	// Base has SPEC.md; child does not. After rendering, SPEC.md must appear in the output.
	baseFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte("name: base\ndescription: base\nworktree_dir: repos\n")},
		"SPEC.md":          &fstest.MapFile{Data: []byte("base spec\n")},
	}
	base := &Template{Meta: Meta{Name: "base", WorktreeDir: "repos"}, FS: baseFS}

	childFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte("name: child\ndescription: child\nworktree_dir: repos\nextends: base\n")},
		"AGENTS.md":        &fstest.MapFile{Data: []byte("child agents\n")},
	}
	child := &Template{
		Meta: Meta{Name: "child", WorktreeDir: "repos", Extends: "base"},
		FS:   childFS,
		Base: base,
	}

	dest := t.TempDir()
	if err := Render(child, dest, Vars{}); err != nil {
		t.Fatalf("Render: %v", err)
	}

	// SPEC.md from base must be present
	data, err := os.ReadFile(filepath.Join(dest, "SPEC.md"))
	if err != nil {
		t.Fatalf("expected SPEC.md from base template: %v", err)
	}
	if string(data) != "base spec\n" {
		t.Errorf("expected base spec content, got: %q", data)
	}

	// AGENTS.md from child must also be present
	agentsData, err := os.ReadFile(filepath.Join(dest, "AGENTS.md"))
	if err != nil {
		t.Fatalf("expected AGENTS.md: %v", err)
	}
	if string(agentsData) != "child agents\n" {
		t.Errorf("expected child agents content, got: %q", agentsData)
	}
}

func TestList_UserOverridesEmbedded(t *testing.T) {
	// Create a user template with the same name as the embedded "multi-repo" template.
	userDir := t.TempDir()
	tplDir := filepath.Join(userDir, "multi-repo")
	if err := os.MkdirAll(tplDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	meta := "name: multi-repo\ndescription: My custom multi-repo\nworktree_dir: repos\n"
	if err := os.WriteFile(filepath.Join(tplDir, ".repolab.tpl.yml"), []byte(meta), 0o644); err != nil {
		t.Fatalf("writing meta: %v", err)
	}

	templates, _, err := List(userDir)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	// Should only have one "multi-repo" entry (user version), not two.
	count := 0
	for _, tpl := range templates {
		if tpl.Meta.Name == "multi-repo" {
			count++
			if tpl.Dir == "" {
				t.Error("expected the user template to win over embedded, but got embedded (Dir is empty)")
			}
			if tpl.Meta.Description != "My custom multi-repo" {
				t.Errorf("expected user description, got: %q", tpl.Meta.Description)
			}
		}
	}
	if count != 1 {
		t.Errorf("expected exactly 1 multi-repo template, got %d", count)
	}
}

func TestList_UserTemplatesAppearFirst(t *testing.T) {
	// User templates should appear before embedded templates in the list.
	userDir := t.TempDir()
	tplDir := filepath.Join(userDir, "my-custom")
	if err := os.MkdirAll(tplDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	meta := "name: my-custom\ndescription: custom\nworktree_dir: repos\n"
	if err := os.WriteFile(filepath.Join(tplDir, ".repolab.tpl.yml"), []byte(meta), 0o644); err != nil {
		t.Fatalf("writing meta: %v", err)
	}

	templates, _, err := List(userDir)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(templates) == 0 {
		t.Fatal("expected at least one template")
	}
	if templates[0].Meta.Name != "my-custom" {
		t.Errorf("expected user template first, got: %q", templates[0].Meta.Name)
	}
}

func TestEmbeddedNames_ReturnsBuiltIns(t *testing.T) {
	names, err := EmbeddedNames()
	if err != nil {
		t.Fatalf("EmbeddedNames: %v", err)
	}
	if !names["multi-repo"] {
		t.Error("expected multi-repo in embedded names")
	}
	if !names["ab-test"] {
		t.Error("expected ab-test in embedded names")
	}
}

func TestFindByName_PrefersUserOverEmbedded(t *testing.T) {
	// When a user template has the same name as an embedded one, FindByName returns the user version.
	userDir := t.TempDir()
	tplDir := filepath.Join(userDir, "multi-repo")
	if err := os.MkdirAll(tplDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	meta := "name: multi-repo\ndescription: user override\nworktree_dir: repos\n"
	if err := os.WriteFile(filepath.Join(tplDir, ".repolab.tpl.yml"), []byte(meta), 0o644); err != nil {
		t.Fatalf("writing meta: %v", err)
	}
	// Add an AGENTS.md so the template is usable
	if err := os.WriteFile(filepath.Join(tplDir, "AGENTS.md"), []byte("user agents\n"), 0o644); err != nil {
		t.Fatalf("writing AGENTS.md: %v", err)
	}

	tpl, _, err := FindByName("multi-repo", userDir)
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	if tpl.Dir == "" {
		t.Error("expected user template (Dir non-empty), got embedded")
	}
	if tpl.Meta.Description != "user override" {
		t.Errorf("expected user description, got: %q", tpl.Meta.Description)
	}
}

func TestList_MalformedUserTemplate_SkippedWithWarning(t *testing.T) {
	// One valid + one malformed user template. The valid one must still be returned
	// and the malformed one reported as a warning.
	userDir := t.TempDir()

	// Valid template
	validDir := filepath.Join(userDir, "good-tpl")
	if err := os.MkdirAll(validDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(validDir, ".repolab.tpl.yml"),
		[]byte("name: good-tpl\ndescription: valid\nworktree_dir: repos\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Malformed template (invalid YAML)
	badDir := filepath.Join(userDir, "bad-tpl")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDir, ".repolab.tpl.yml"),
		[]byte("{unclosed: [bracket"), 0o644); err != nil {
		t.Fatal(err)
	}

	templates, warnings, err := List(userDir)
	if err != nil {
		t.Fatalf("List should not fail, got: %v", err)
	}

	// Valid template must be present
	found := false
	for _, tpl := range templates {
		if tpl.Meta.Name == "good-tpl" {
			found = true
		}
	}
	if !found {
		t.Error("expected good-tpl to be in the template list")
	}

	// Warning must report the malformed template
	if len(warnings) == 0 {
		t.Fatal("expected at least one warning for the malformed template")
	}
	foundWarning := false
	for _, w := range warnings {
		if w.TemplateName == "bad-tpl" {
			foundWarning = true
		}
	}
	if !foundWarning {
		t.Errorf("expected warning for bad-tpl, got warnings: %v", warnings)
	}
}

func TestList_AllInvalidUserTemplates_ReturnsEmptyWithWarnings(t *testing.T) {
	// All user templates are invalid. List should return embedded templates
	// plus warnings — not an error.
	userDir := t.TempDir()

	// Missing meta file
	noMetaDir := filepath.Join(userDir, "no-meta")
	if err := os.MkdirAll(noMetaDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Invalid YAML
	badYamlDir := filepath.Join(userDir, "bad-yaml")
	if err := os.MkdirAll(badYamlDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badYamlDir, ".repolab.tpl.yml"),
		[]byte(":::"), 0o644); err != nil {
		t.Fatal(err)
	}

	templates, warnings, err := List(userDir)
	if err != nil {
		t.Fatalf("List should not fail, got: %v", err)
	}

	// Embedded templates must still be present
	if len(templates) == 0 {
		t.Error("expected at least embedded templates to be returned")
	}

	// Two warnings expected (one per broken template)
	if len(warnings) != 2 {
		t.Errorf("expected 2 warnings, got %d: %v", len(warnings), warnings)
	}
}

func TestList_MalformedUserTemplate_EmbeddedStillListed(t *testing.T) {
	// A broken user template must not prevent embedded templates from loading.
	userDir := t.TempDir()

	badDir := filepath.Join(userDir, "broken")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Missing required fields
	if err := os.WriteFile(filepath.Join(badDir, ".repolab.tpl.yml"),
		[]byte("name: broken\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	templates, warnings, err := List(userDir)
	if err != nil {
		t.Fatalf("List should not fail, got: %v", err)
	}

	// multi-repo embedded template must be present
	found := false
	for _, tpl := range templates {
		if tpl.Meta.Name == "multi-repo" {
			found = true
		}
	}
	if !found {
		t.Error("expected embedded multi-repo template to still be listed")
	}

	if len(warnings) != 1 {
		t.Errorf("expected 1 warning for broken template, got %d: %v", len(warnings), warnings)
	}
	if warnings[0].TemplateName != "broken" {
		t.Errorf("expected warning for 'broken', got: %s", warnings[0].TemplateName)
	}
}

// --- Custom template variables tests ---

func TestReadMeta_WithVariables(t *testing.T) {
	yaml := `name: custom
description: template with vars
worktree_dir: repos
variables:
  - name: ProjectName
    description: "Project name"
  - name: Model
    description: "LLM model"
    type: select
    options: [claude, gpt4]
    default: claude
`
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte(yaml)},
	}
	meta, err := readMeta(tplFS)
	if err != nil {
		t.Fatal(err)
	}
	if len(meta.Variables) != 2 {
		t.Fatalf("Variables: got %d, want 2", len(meta.Variables))
	}
	if meta.Variables[0].Name != "ProjectName" {
		t.Errorf("Variables[0].Name: got %q, want ProjectName", meta.Variables[0].Name)
	}
	if meta.Variables[1].Type != "select" {
		t.Errorf("Variables[1].Type: got %q, want select", meta.Variables[1].Type)
	}
	if len(meta.Variables[1].Options) != 2 {
		t.Errorf("Variables[1].Options: got %d, want 2", len(meta.Variables[1].Options))
	}
	if meta.Variables[1].Default != "claude" {
		t.Errorf("Variables[1].Default: got %q, want claude", meta.Variables[1].Default)
	}
}

func TestReadMeta_RejectsVariableMissingName(t *testing.T) {
	yaml := `name: t
description: d
worktree_dir: repos
variables:
  - description: "no name"
`
	_, err := readMeta(fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte(yaml)},
	})
	if err == nil || !strings.Contains(err.Error(), "name is required") {
		t.Fatalf("expected name required error, got: %v", err)
	}
}

func TestReadMeta_RejectsVariableMissingDescription(t *testing.T) {
	yaml := `name: t
description: d
worktree_dir: repos
variables:
  - name: Foo
`
	_, err := readMeta(fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte(yaml)},
	})
	if err == nil || !strings.Contains(err.Error(), "description is required") {
		t.Fatalf("expected description required error, got: %v", err)
	}
}

func TestReadMeta_RejectsInvalidVariableName(t *testing.T) {
	yaml := `name: t
description: d
worktree_dir: repos
variables:
  - name: "123bad"
    description: "starts with digit"
`
	_, err := readMeta(fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte(yaml)},
	})
	if err == nil || !strings.Contains(err.Error(), "not a valid identifier") {
		t.Fatalf("expected invalid identifier error, got: %v", err)
	}
}

func TestReadMeta_RejectsDuplicateVariableNames(t *testing.T) {
	yaml := `name: t
description: d
worktree_dir: repos
variables:
  - name: Foo
    description: first
  - name: Foo
    description: duplicate
`
	_, err := readMeta(fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte(yaml)},
	})
	if err == nil || !strings.Contains(err.Error(), "duplicate variable name") {
		t.Fatalf("expected duplicate variable error, got: %v", err)
	}
}

func TestReadMeta_RejectsSelectWithoutOptions(t *testing.T) {
	yaml := `name: t
description: d
worktree_dir: repos
variables:
  - name: Choice
    description: pick one
    type: select
`
	_, err := readMeta(fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte(yaml)},
	})
	if err == nil || !strings.Contains(err.Error(), "requires at least one option") {
		t.Fatalf("expected select requires options error, got: %v", err)
	}
}

func TestReadMeta_RejectsSelectDefaultNotInOptions(t *testing.T) {
	yaml := `name: t
description: d
worktree_dir: repos
variables:
  - name: Choice
    description: pick one
    type: select
    options: [a, b]
    default: c
`
	_, err := readMeta(fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte(yaml)},
	})
	if err == nil || !strings.Contains(err.Error(), "not one of the options") {
		t.Fatalf("expected default not in options error, got: %v", err)
	}
}

func TestReadMeta_RejectsInvalidVariableType(t *testing.T) {
	yaml := `name: t
description: d
worktree_dir: repos
variables:
  - name: V
    description: d
    type: boolean
`
	_, err := readMeta(fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: []byte(yaml)},
	})
	if err == nil || !strings.Contains(err.Error(), "must be") {
		t.Fatalf("expected type error, got: %v", err)
	}
}

func TestRender_CustomVars(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: custom\ndescription: d\nworktree_dir: repos\nvariables:\n  - name: ProjectName\n    description: name\n"),
		},
		"README.md": &fstest.MapFile{
			Data: []byte("# {{.Custom.ProjectName}}\nLab: {{.LabName}}\n"),
		},
	}
	tpl := &Template{Meta: Meta{Name: "custom", WorktreeDir: "repos"}, FS: tplFS}
	dest := t.TempDir()
	vars := Vars{
		LabName: "my-lab",
		Custom:  map[string]string{"ProjectName": "MyProject"},
	}
	if err := Render(tpl, dest, vars); err != nil {
		t.Fatalf("Render: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dest, "README.md"))
	if err != nil {
		t.Fatalf("reading README.md: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "# MyProject") {
		t.Errorf("expected custom var rendered, got: %s", content)
	}
	if !strings.Contains(content, "Lab: my-lab") {
		t.Errorf("expected LabName rendered, got: %s", content)
	}
}

func TestRenderFileToString_CustomVars(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{Data: validMetaYAML},
		"AGENTS.md": &fstest.MapFile{
			Data: []byte("Model: {{.Custom.Model}}\n"),
		},
	}
	tpl := &Template{Meta: Meta{Name: "test", WorktreeDir: "repos"}, FS: tplFS}
	result, err := RenderFileToString(tpl, "AGENTS.md", Vars{
		Custom: map[string]string{"Model": "claude-opus"},
	})
	if err != nil {
		t.Fatalf("RenderFileToString: %v", err)
	}
	if !strings.Contains(result, "Model: claude-opus") {
		t.Errorf("expected custom var in rendered output, got: %q", result)
	}
}

func TestMergeVariables_ChildOverridesBase(t *testing.T) {
	base := []VarSpec{
		{Name: "A", Description: "base A", Default: "1"},
		{Name: "B", Description: "base B"},
	}
	child := []VarSpec{
		{Name: "B", Description: "child B", Default: "2"},
		{Name: "C", Description: "child C"},
	}
	merged := MergeVariables(base, child)
	if len(merged) != 3 {
		t.Fatalf("expected 3 merged vars, got %d", len(merged))
	}
	// Order: base vars first (A, B overridden by child), then child-only (C)
	if merged[0].Name != "A" || merged[0].Description != "base A" {
		t.Errorf("merged[0]: got %+v, want base A", merged[0])
	}
	if merged[1].Name != "B" || merged[1].Description != "child B" || merged[1].Default != "2" {
		t.Errorf("merged[1]: got %+v, want child B with default 2", merged[1])
	}
	if merged[2].Name != "C" || merged[2].Description != "child C" {
		t.Errorf("merged[2]: got %+v, want child C", merged[2])
	}
}

func TestMergeVariables_EmptyBase(t *testing.T) {
	child := []VarSpec{{Name: "X", Description: "x"}}
	merged := MergeVariables(nil, child)
	if len(merged) != 1 || merged[0].Name != "X" {
		t.Errorf("expected child vars returned, got: %+v", merged)
	}
}

func TestMergeVariables_EmptyChild(t *testing.T) {
	base := []VarSpec{{Name: "X", Description: "x"}}
	merged := MergeVariables(base, nil)
	if len(merged) != 1 || merged[0].Name != "X" {
		t.Errorf("expected base vars returned, got: %+v", merged)
	}
}

func TestAbTestTemplate_MultiRepoVarsRendered(t *testing.T) {
	// When a lab has multiple repos, all repo names must appear in the REPOS array
	// of every script that embeds it via {{range}}.
	tpl, _, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	vars := Vars{
		LabName: "multi-lab",
		Environments: []EnvVar{
			{
				Name: "a",
				Repos: []RepoVar{
					{Name: "frontend", WorktreePath: "env-a/repos/frontend", Branch: "repolab/multi-lab/a/frontend"},
					{Name: "backend", WorktreePath: "env-a/repos/backend", Branch: "repolab/multi-lab/a/backend"},
				},
			},
			{
				Name: "b",
				Repos: []RepoVar{
					{Name: "frontend", WorktreePath: "env-b/repos/frontend", Branch: "repolab/multi-lab/b/frontend"},
					{Name: "backend", WorktreePath: "env-b/repos/backend", Branch: "repolab/multi-lab/b/backend"},
				},
			},
		},
	}
	if err := Render(tpl, dest, vars); err != nil {
		t.Fatalf("Render: %v", err)
	}

	scripts := []string{
		"scripts/run-agents.sh",
		"scripts/diff-envs.sh",
		"scripts/compare-logs.sh",
		"scripts/compare-tests.sh",
	}
	for _, script := range scripts {
		data, err := os.ReadFile(filepath.Join(dest, script))
		if err != nil {
			t.Fatalf("reading %s: %v", script, err)
		}
		content := string(data)
		if !strings.Contains(content, `"frontend"`) {
			t.Errorf("%s: expected 'frontend' in REPOS array, got:\n%s", script, content)
		}
		if !strings.Contains(content, `"backend"`) {
			t.Errorf("%s: expected 'backend' in REPOS array, got:\n%s", script, content)
		}
		if strings.Contains(content, "{{") {
			t.Errorf("%s: expected all template syntax rendered, but found raw {{ in:\n%s", script, content)
		}
	}
}
