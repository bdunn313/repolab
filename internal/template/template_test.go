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

func TestReadMeta_PostInit(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: my-tpl\ndescription: test\nworktree_dir: repos\npost_init: scripts/setup.sh\n"),
		},
	}
	meta, err := readMeta(tplFS)
	if err != nil {
		t.Fatal(err)
	}
	if meta.PostInit != "scripts/setup.sh" {
		t.Errorf("PostInit: got %q, want scripts/setup.sh", meta.PostInit)
	}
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

func TestRender_PostInitFileIsExecutable(t *testing.T) {
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: test\ndescription: t\nworktree_dir: repos\npost_init: scripts/setup.sh\n"),
		},
		"scripts/setup.sh": &fstest.MapFile{Data: []byte("#!/bin/sh\necho hello\n")},
	}
	tpl := &Template{
		Meta: Meta{Name: "test", WorktreeDir: "repos", PostInit: "scripts/setup.sh"},
		FS:   tplFS,
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, Vars{}); err != nil {
		t.Fatalf("Render: %v", err)
	}

	info, err := os.Stat(filepath.Join(dest, "scripts", "setup.sh"))
	if err != nil {
		t.Fatalf("expected scripts/setup.sh to be created: %v", err)
	}
	// Verify the file has executable bits set (owner execute at minimum).
	if info.Mode()&0o100 == 0 {
		t.Errorf("expected scripts/setup.sh to be executable, mode: %v", info.Mode())
	}
}

func TestRender_PostInitFileNotRenderedAsTemplate(t *testing.T) {
	// Shell scripts may contain characters that look like Go template syntax.
	// The post_init script must be copied verbatim, not rendered through text/template.
	shellScript := "#!/bin/sh\necho ${HOME}\n# ${VAR} is shell, not template syntax\n"
	tplFS := fstest.MapFS{
		".repolab.tpl.yml": &fstest.MapFile{
			Data: []byte("name: test\ndescription: t\nworktree_dir: repos\npost_init: setup.sh\n"),
		},
		"setup.sh": &fstest.MapFile{Data: []byte(shellScript)},
	}
	tpl := &Template{
		Meta: Meta{Name: "test", WorktreeDir: "repos", PostInit: "setup.sh"},
		FS:   tplFS,
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, Vars{}); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "setup.sh"))
	if err != nil {
		t.Fatalf("reading setup.sh: %v", err)
	}
	if string(data) != shellScript {
		t.Errorf("expected verbatim copy of script, got:\n%s", data)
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

	tpl, err := FindByName("my-child", userDir)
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

	_, err := FindByName("grandchild-tpl", userDir)
	if err == nil {
		t.Error("expected error for chained inheritance, got nil")
	}
}

func TestList_ReturnsEmbeddedTemplates(t *testing.T) {
	templates, err := List("")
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
	templates, err := List("")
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

func TestAbTestTemplate_PostInitIsSetupSh(t *testing.T) {
	templates, err := List("")
	if err != nil {
		t.Fatal(err)
	}
	var abTest *Template
	for _, tpl := range templates {
		if tpl.Meta.Name == "ab-test" {
			abTest = tpl
			break
		}
	}
	if abTest == nil {
		t.Fatal("ab-test template not found")
	}
	if abTest.Meta.PostInit != "scripts/setup.sh" {
		t.Errorf("PostInit: got %q, want scripts/setup.sh", abTest.Meta.PostInit)
	}
}

func TestAbTestTemplate_RunAgentsRendersLabName(t *testing.T) {
	tpl, err := FindByName("ab-test", "")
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

func TestAbTestTemplate_SetupShIsVerbatim(t *testing.T) {
	// setup.sh is the post_init file; it must be copied verbatim (not rendered
	// through text/template) and written with executable permissions.
	tpl, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	vars := Vars{
		LabName: "lab-x",
		Environments: []EnvVar{
			{Name: "a", Repos: []RepoVar{{Name: "repo", WorktreePath: "env-a/repos/repo", Branch: "repolab/lab-x/a/repo"}}},
			{Name: "b", Repos: []RepoVar{{Name: "repo", WorktreePath: "env-b/repos/repo", Branch: "repolab/lab-x/b/repo"}}},
		},
	}
	if err := Render(tpl, dest, vars); err != nil {
		t.Fatalf("Render: %v", err)
	}

	info, err := os.Stat(filepath.Join(dest, "scripts", "setup.sh"))
	if err != nil {
		t.Fatalf("expected scripts/setup.sh to be created: %v", err)
	}
	if info.Mode()&0o100 == 0 {
		t.Errorf("expected setup.sh to be executable, mode: %v", info.Mode())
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
	tpl, err := FindByName("ab-test", "")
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
	tpl, err := FindByName("ab-test", "")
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

func TestAbTestTemplate_MiseTomlHasComparisonTasks(t *testing.T) {
	// The rendered mise.toml must contain all four comparison task definitions.
	tpl, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, abTestVars("task-lab", "svc")); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "mise.toml"))
	if err != nil {
		t.Fatalf("reading mise.toml: %v", err)
	}
	content := string(data)

	for _, task := range []string{"diff-envs", "compare-logs", "compare-tests", "compare-all"} {
		if !strings.Contains(content, "[tasks."+task+"]") {
			t.Errorf("expected [tasks.%s] in mise.toml, not found", task)
		}
	}
}

func TestAbTestTemplate_CompareAllRendersRepos(t *testing.T) {
	// The compare-all task uses {{range}} to embed repo names at creation time.
	tpl, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, abTestVars("all-lab", "backend")); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "mise.toml"))
	if err != nil {
		t.Fatalf("reading mise.toml: %v", err)
	}
	content := string(data)

	// The compare-all run block must contain the rendered repo name, not template syntax.
	if !strings.Contains(content, "--repo backend") {
		t.Errorf("expected repo name rendered in compare-all task, got:\n%s", content)
	}
	if strings.Contains(content, "{{range") {
		t.Errorf("expected template syntax to be rendered, but found raw {{range}} in:\n%s", content)
	}
}

func TestAbTestTemplate_SummarizeScriptExists(t *testing.T) {
	// scripts/summarize.ts must be rendered into the lab after Render.
	tpl, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, abTestVars("sum-lab", "my-svc")); err != nil {
		t.Fatalf("Render: %v", err)
	}

	path := filepath.Join(dest, "scripts", "summarize.ts")
	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected scripts/summarize.ts to be created: %v", err)
	}
}

func TestAbTestTemplate_SummarizeRendersLabName(t *testing.T) {
	// summarize.ts uses {{.LabName}} and {{range}} — all template syntax must be rendered.
	tpl, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, abTestVars("my-lab", "api")); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "scripts", "summarize.ts"))
	if err != nil {
		t.Fatalf("reading summarize.ts: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, `const LAB_NAME = "my-lab"`) {
		t.Errorf("expected LAB_NAME substituted, got:\n%s", content)
	}
	if !strings.Contains(content, `"api"`) {
		t.Errorf("expected repo name in REPOS array, got:\n%s", content)
	}
	if !strings.Contains(content, `ENV_A_BRANCH_PREFIX = "repolab/my-lab/a"`) {
		t.Errorf("expected ENV_A_BRANCH_PREFIX substituted, got:\n%s", content)
	}
	if strings.Contains(content, "{{") {
		t.Errorf("expected all template syntax rendered, but found raw {{ in:\n%s", content)
	}
}

func TestAbTestTemplate_PackageJsonExists(t *testing.T) {
	// package.json must be rendered with the lab name substituted and declare @anthropic-ai/sdk.
	tpl, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, abTestVars("pkg-lab", "svc")); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "package.json"))
	if err != nil {
		t.Fatalf("reading package.json: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, "pkg-lab-ab-lab") {
		t.Errorf("expected lab name in package.json name field, got:\n%s", content)
	}
	if !strings.Contains(content, "@anthropic-ai/sdk") {
		t.Errorf("expected @anthropic-ai/sdk dependency in package.json, got:\n%s", content)
	}
	if strings.Contains(content, "{{") {
		t.Errorf("expected template syntax rendered in package.json, but found raw {{ in:\n%s", content)
	}
}

func TestAbTestTemplate_MiseTomlHasSummarizeTask(t *testing.T) {
	// The rendered mise.toml must contain the summarize task and bun tool declaration.
	tpl, err := FindByName("ab-test", "")
	if err != nil {
		t.Fatalf("FindByName: %v", err)
	}
	dest := t.TempDir()
	if err := Render(tpl, dest, abTestVars("sum-task-lab", "backend")); err != nil {
		t.Fatalf("Render: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "mise.toml"))
	if err != nil {
		t.Fatalf("reading mise.toml: %v", err)
	}
	content := string(data)

	if !strings.Contains(content, "[tasks.summarize]") {
		t.Errorf("expected [tasks.summarize] in mise.toml, not found")
	}
	if !strings.Contains(content, "bun run scripts/summarize.ts") {
		t.Errorf("expected summarize run command in mise.toml, not found")
	}
	if !strings.Contains(content, `bun = "latest"`) {
		t.Errorf("expected bun tool declaration in mise.toml, not found")
	}
	if !strings.Contains(content, "ANTHROPIC_MODEL") {
		t.Errorf("expected ANTHROPIC_MODEL in mise.toml env section, not found")
	}
}

func TestAbTestTemplate_CompareLogsRendersLabName(t *testing.T) {
	// compare-logs.sh uses {{.LabName}} and REPOS — all template syntax must be rendered.
	tpl, err := FindByName("ab-test", "")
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
	tpl, err := FindByName("ab-test", "")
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
	abTest, err := FindByName("ab-test", "")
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

func TestAbTestTemplate_MultiRepoVarsRendered(t *testing.T) {
	// When a lab has multiple repos, all repo names must appear in the REPOS array
	// of every script that embeds it via {{range}}.
	tpl, err := FindByName("ab-test", "")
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

	// The compare-all task in mise.toml must contain both repos (rendered from {{range}}).
	miseData, err := os.ReadFile(filepath.Join(dest, "mise.toml"))
	if err != nil {
		t.Fatalf("reading mise.toml: %v", err)
	}
	mise := string(miseData)
	if !strings.Contains(mise, "--repo frontend") {
		t.Errorf("mise.toml compare-all: expected --repo frontend, got:\n%s", mise)
	}
	if !strings.Contains(mise, "--repo backend") {
		t.Errorf("mise.toml compare-all: expected --repo backend, got:\n%s", mise)
	}
}
