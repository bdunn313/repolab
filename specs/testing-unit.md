# Unit Testing: Data Layer & Template Rendering

## Status
**IMPLEMENTED** — all three test files exist and pass (`go test ./internal/...`).

### Completed
- `internal/lab/state_test.go` — round-trip, file creation, missing file, empty repos
- `internal/template/template_test.go` — readMeta (valid/missing/invalid YAML), Render (var substitution, skips meta, subdirectories, gitkeep, invalid syntax), List smoke test
- `internal/git/worktree_test.go` — BranchName and RepoName table-driven tests

### Remaining / Future Work
- ~~Optional config testability refactor (`loadFrom(cfgDir string)`)~~ — **DONE** 2026-02-27: extracted `loadFrom(cfgDir)` and `saveToDir(cfg, cfgDir)` in `internal/config/config.go`; added `internal/config/config_test.go` with six tests covering defaults, round-trip, file creation, tilde expansion, invalid TOML, and empty repos.

---

This spec covers the highest-ROI targets: the persistence layer,
the template rendering engine, and pure utility functions.

## Guiding Principle
Use only the Go standard library — `testing`, `testing/fstest`, `t.TempDir()`.
No mocking frameworks. No additional dependencies.

---

## 1. `internal/lab/state_test.go`

Tests the YAML persistence layer for lab state. A silent bug here would corrupt
all `.repolab.yml` files. Easy to test: write state to a temp dir, read it back.

### Cases to cover

**Round-trip (most important)**
```go
func TestWriteReadState_RoundTrip(t *testing.T) {
    dir := t.TempDir()
    want := &State{
        Name:      "test-lab",
        CreatedAt: time.Now().UTC().Truncate(time.Second),
        Template:  "multi-repo",
        Repos: []RepoState{
            {Name: "repo-a", Path: "/code/repo-a", WorktreePath: "repos/repo-a", Branch: "repolab/test-lab/repo-a"},
        },
    }
    if err := WriteState(dir, want); err != nil {
        t.Fatalf("WriteState: %v", err)
    }
    got, err := ReadState(dir)
    if err != nil {
        t.Fatalf("ReadState: %v", err)
    }
    // compare fields: Name, Template, Repos slice, CreatedAt
}
```

**File is created at expected path**
```go
func TestWriteState_CreatesFile(t *testing.T) {
    dir := t.TempDir()
    _ = WriteState(dir, &State{Name: "x"})
    if _, err := os.Stat(filepath.Join(dir, ".repolab.yml")); err != nil {
        t.Error("expected .repolab.yml to exist")
    }
}
```

**Error when file missing**
```go
func TestReadState_MissingFile(t *testing.T) {
    _, err := ReadState(t.TempDir())
    if err == nil {
        t.Error("expected error for missing state file")
    }
}
```

**Empty repos slice survives round-trip**
Check that `Repos: nil` and `Repos: []RepoState{}` are handled without panic.

### Notes
- Use `time.Now().UTC().Truncate(time.Second)` to avoid nanosecond precision issues in YAML
- No external dependencies required

---

## 2. `internal/template/template_test.go`

Tests the core feature: template metadata loading and file rendering.
The key insight is that `Render()` and `readMeta()` both accept `fs.FS`,
so `testing/fstest.MapFS` gives a zero-dependency in-memory filesystem.

### `readMeta` tests (unexported — test within same package, file ends in `_test.go` with `package template`)

```go
func TestReadMeta_Valid(t *testing.T) {
    tplFS := fstest.MapFS{
        ".repolab.tpl.yml": &fstest.MapFile{
            Data: []byte("name: my-tpl\ndescription: test\nworktree_dir: repos\n"),
        },
    }
    meta, err := readMeta(tplFS)
    if err != nil { t.Fatal(err) }
    if meta.Name != "my-tpl" { t.Errorf("got %q, want my-tpl", meta.Name) }
    if meta.WorktreeDir != "repos" { t.Errorf("got %q, want repos", meta.WorktreeDir) }
}

func TestReadMeta_MissingFile(t *testing.T) {
    _, err := readMeta(fstest.MapFS{})
    if err == nil { t.Error("expected error") }
}

func TestReadMeta_InvalidYAML(t *testing.T) {
    tplFS := fstest.MapFS{
        ".repolab.tpl.yml": &fstest.MapFile{Data: []byte(":::bad yaml:::")},
    }
    _, err := readMeta(tplFS)
    if err == nil { t.Error("expected error for invalid YAML") }
}
```

### `Render` tests

```go
func TestRender_SubstitutesVars(t *testing.T) {
    tplFS := fstest.MapFS{
        ".repolab.tpl.yml": &fstest.MapFile{
            Data: []byte("name: test\ndescription: t\nworktree_dir: repos\n"),
        },
        "AGENTS.md": &fstest.MapFile{
            Data: []byte("# Lab: {{.LabName}}\n"),
        },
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
    data, _ := os.ReadFile(filepath.Join(dest, "AGENTS.md"))
    if !strings.Contains(string(data), "my-lab") {
        t.Errorf("expected LabName substituted, got: %s", data)
    }
}

func TestRender_SkipsMetaFile(t *testing.T) {
    // Assert .repolab.tpl.yml is not written to the destination
}

func TestRender_CreatesSubdirectories(t *testing.T) {
    // Template with analysis/README.md — assert directory created
    tplFS := fstest.MapFS{
        ".repolab.tpl.yml": ...,
        "analysis/README.md": &fstest.MapFile{Data: []byte("hello")},
    }
    // assert filepath.Join(dest, "analysis", "README.md") exists
}

func TestRender_GitkeepCreatesEmptyFile(t *testing.T) {
    // .gitkeep should produce an empty file without template rendering
}

func TestRender_InvalidTemplateSyntax(t *testing.T) {
    // File with {{.Unclosed — should return an error, not panic
    tplFS := fstest.MapFS{
        ".repolab.tpl.yml": ...,
        "bad.md": &fstest.MapFile{Data: []byte("{{.Unclosed")},
    }
    err := Render(tpl, t.TempDir(), vars)
    if err == nil { t.Error("expected error for invalid template syntax") }
}
```

### `List` with embedded templates (smoke test)

```go
func TestList_ReturnsEmbeddedTemplates(t *testing.T) {
    templates, err := List("")
    if err != nil { t.Fatal(err) }
    if len(templates) == 0 { t.Error("expected at least one embedded template") }
    // Confirm multi-repo is present
    found := false
    for _, tpl := range templates {
        if tpl.Meta.Name == "multi-repo" { found = true }
    }
    if !found { t.Error("expected multi-repo template") }
}
```

---

## 3. `internal/git/worktree_test.go`

Two pure string functions. Zero dependencies.

```go
func TestBranchName(t *testing.T) {
    cases := []struct{ lab, repo, want string }{
        {"my-lab", "repo-a", "repolab/my-lab/repo-a"},
        {"lab-with-dashes", "my-repo", "repolab/lab-with-dashes/my-repo"},
    }
    for _, tc := range cases {
        if got := BranchName(tc.lab, tc.repo); got != tc.want {
            t.Errorf("BranchName(%q, %q) = %q, want %q", tc.lab, tc.repo, got, tc.want)
        }
    }
}

func TestRepoName(t *testing.T) {
    cases := []struct{ path, want string }{
        {"/Users/brad/Code/repo-a", "repo-a"},
        {"/Users/brad/Code/my.repo.git", "my.repo"}, // .git suffix stripped
        {"repo-b", "repo-b"},
    }
    for _, tc := range cases {
        if got := RepoName(tc.path); got != tc.want {
            t.Errorf("RepoName(%q) = %q, want %q", tc.path, got, tc.want)
        }
    }
}
```

---

## Optional: Config testability refactor

`internal/config/config.go`'s `Load()` is hardcoded to `~/.config/repolab/`.
To make it testable without touching `$HOME`, add a minimal unexported variant:

```go
// loadFrom is the testable core of Load(), accepting an explicit config directory.
func loadFrom(cfgDir string) (*Config, error) { ... }

// Load calls loadFrom with the standard config dir.
func Load() (*Config, error) {
    cfgDir, err := Dir()
    if err != nil { return nil, err }
    return loadFrom(cfgDir)
}
```

Then `config_test.go` can call `loadFrom(t.TempDir())` and test a `Save` + `loadFrom` round-trip.
This is worth doing if config management is extended (see `specs/config-management.md`).

---

## Running Tests

```bash
go test ./internal/...
go test -v ./internal/lab/...
go test -v ./internal/template/...
go test -v ./internal/git/...
```
