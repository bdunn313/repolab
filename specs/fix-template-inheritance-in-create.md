# Fix: Template Inheritance Broken in `lab create` and `template preview`

## Status
DONE

## Summary
Fixed template inheritance in three places:
1. **`cmd/lab/create.go`**: Replaced the manual `for` loop that matched by name with a `FindByName` call, so the `Base` field is always populated before the template is used for rendering or AGENTS.md preview.
2. **`internal/template/template.go` — `ReadAgentsMD`**: Added a recursive fallback to `t.Base` when the child template does not have `AGENTS.md`, so `template preview` no longer errors on inherited-only files.
3. **`internal/template/template.go` — `RenderFileToString`**: Applied the same fallback — when the child doesn't have the requested file and `t.Base` is set, the base is consulted. This fixes the AGENTS.md preview inside `lab create` for child templates.

Added five new tests in `internal/template/template_test.go`: `TestReadAgentsMD_FallsBackToBase`, `TestReadAgentsMD_ChildOverridesBase`, `TestRenderFileToString_FallsBackToBase`, `TestRenderFileToString_NoBaseNoFile_ReturnsEmpty`, and `TestRender_InheritedFiles`. All existing tests continue to pass.

## Overview

`cmd/lab/create.go` discovers templates via `itemplate.List()`, which does **not** resolve
the `Base` field. The selected template is passed directly to `ilab.Create` with `Base ==
nil`. In `itemplate.Render()`, the base-first guard is therefore never entered:

```go
func Render(t *Template, destDir string, vars Vars) error {
    if t.Base != nil { // always false — Base was never populated
        ...
    }
    return renderFiles(t, destDir, vars)
}
```

Any user template with `extends:` in its `.repolab.tpl.yml` will silently drop all
inherited files from the base template.

The same bug affects `template preview`: `ReadAgentsMD` only reads from the child's `fs.FS`.
If the child doesn't override `AGENTS.md` (inheriting it entirely from the base), preview
returns an error — "reading AGENTS.md: file does not exist".

The `AGENTS.md` preview inside `lab create` (`RenderFileToString`) has the same gap.

## Root Cause

`FindByName` is the only function that resolves inheritance (populates `t.Base`). It is
called by `template preview` but the result is discarded and `ReadAgentsMD` doesn't use
`t.Base`. It is never called by `lab create` at all — `create` uses `List` then a manual
name-match loop.

## What Needs to Change

### `cmd/lab/create.go`

After the TUI template selection, replace the manual loop with a `FindByName` call so that
inheritance is resolved before the template is used:

```go
// Replace:
var selectedTpl *itemplate.Template
for _, t := range templates {
    if t.Meta.Name == selectedTplName {
        selectedTpl = t
        break
    }
}

// With:
selectedTpl, err := itemplate.FindByName(selectedTplName, cfg.TemplatesDir)
if err != nil {
    return fmt.Errorf("loading template: %w", err)
}
```

The `templates` slice used for TUI options can remain from `List()` — it is only used to
build the picker. The resolved template replaces the unresolved one before any rendering.

### `internal/template/template.go` — `ReadAgentsMD`

Fall back to the base template's FS when the child doesn't have `AGENTS.md`:

```go
func ReadAgentsMD(t *Template) (string, error) {
    data, err := fs.ReadFile(t.FS, "AGENTS.md")
    if err != nil {
        if t.Base != nil {
            return ReadAgentsMD(t.Base)
        }
        return "", fmt.Errorf("reading AGENTS.md: %w", err)
    }
    return string(data), nil
}
```

### `internal/template/template.go` — `RenderFileToString`

Apply the same fallback: if the file is not found in the child FS and `t.Base != nil`,
attempt to read and render from the base FS.

## Tests

Add to `internal/template/template_test.go`:

**`TestRender_InheritedFiles`** — MapFS with a base template containing `SPEC.md` and a
child template that extends it but has no `SPEC.md`. Render the child; assert `SPEC.md`
appears in the output directory.

**`TestReadAgentsMD_FallsBackToBase`** — MapFS child template has no `AGENTS.md`; base
has one. Assert `ReadAgentsMD` returns the base content.

**`TestRenderFileToString_FallsBackToBase`** — same setup as above for `RenderFileToString`.

**`TestCreate_InheritanceResolved`** (integration, if feasible) — create a lab using a
child template; assert a file that only exists in the base is written to the lab dir.

## Out of Scope

- Chained inheritance (base extending another base) — already blocked at the `findBase`
  level with a clear error; leave that constraint in place.
- Merging `AGENTS.md` content from base and child (overlay only — child wins if it
  provides the file).
