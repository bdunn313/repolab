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
