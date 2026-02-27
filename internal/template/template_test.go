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
