# `template new`: Add `--base` Flag for Custom Starting Points

## Status
DONE

## Summary

Added `--base` string flag (default `"multi-repo"`) to `cmd/template/new.go`. The flag
is registered in a new `init()` func in `new.go` and passed to `itemplate.FindByName` so
any available template (embedded or user-defined) can be used as the scaffolding starting
point. Updated `Short` and `Long` descriptions to document the flag.

Updated `Scaffold` in `internal/template/template.go`: instead of constructing a `Meta`
from scratch (copying only `WorktreeDir`), the function now starts from `base.Meta` and
overrides only `Name` and `Description`. `Extends` and `PostInit` are explicitly cleared
so the scaffolded template is standalone. This ensures that scaffolding from `ab-test`
preserves the `Environments` block in the new template's `.repolab.tpl.yml`.

Added two tests to `internal/template/template_test.go`:
- `TestScaffold_FromAbTest_PreservesEnvironments` — scaffolds from the embedded ab-test
  and asserts the resulting `.repolab.tpl.yml` contains both environment entries (a, b).
- `TestScaffold_ClearsExtendsAndPostInit` — scaffolds from a base with `extends` and
  `post_init` set; asserts both fields are empty and `WorktreeDir` is preserved.

## Overview

`repolab template new <name>` always scaffolds from the built-in `multi-repo` template
(hardcoded in `cmd/template/new.go`):

```go
base, err := itemplate.FindByName("multi-repo", "")
```

There is no way to scaffold a new template starting from `ab-test` or from a user-defined
template. Teams building variations of the A/B harness must manually copy and edit the
ab-test directory.

The command's `Long` description calls this out explicitly: "copying the built-in
multi-repo template."

## What Needs to Change

### `cmd/template/new.go`

Add a `--base` string flag (default `"multi-repo"`) and use it to resolve the starting
template:

```go
var newBaseFlag string

func init() {
    newCmd.Flags().StringVar(&newBaseFlag, "base", "multi-repo",
        "Template to use as a starting point")
}

func runNew(cmd *cobra.Command, args []string) error {
    ...
    base, err := itemplate.FindByName(newBaseFlag, cfg.TemplatesDir)
    if err != nil {
        return fmt.Errorf("finding base template %q: %w", newBaseFlag, err)
    }
    ...
}
```

Update the `Long` description and the short help string to reference the flag.

### `internal/template/template.go` — `Scaffold`

`Scaffold` currently writes a new `.repolab.tpl.yml` that does not set `WorktreeDir`
from the base when using `ab-test` (which has no top-level `WorktreeDir` — it uses per-env
`worktree_dir` in `Environments`). Ensure `Scaffold` copies the `Environments` field when
the base has them, or at minimum preserves the full base `Meta` and only overrides `Name`
and `Description`:

```go
func Scaffold(base *Template, destDir, name, description string) error {
    ...
    meta := base.Meta        // start from base meta
    meta.Name = name
    meta.Description = description
    meta.Extends = ""        // new template is standalone, not inheriting
    meta.PostInit = ""       // post_init is template-specific; clear it
    ...
}
```

This ensures that a template scaffolded from `ab-test` gets the `environments:` block
copied into its `.repolab.tpl.yml`.

## Tests

Add to `internal/template/template_test.go`:

**`TestScaffold_FromAbTest_PreservesEnvironments`** — scaffold a new template using
`ab-test` as base; assert the resulting `.repolab.tpl.yml` contains `environments:` with
both `a` and `b` entries.

**`TestScaffold_ClearsExtendsAndPostInit`** — scaffold from any base that has `extends`
or `post_init` set; assert those fields are empty in the scaffolded template.

Add to `cmd/template/` (if cmd-level smoke tests are added in future; skip for now per
project convention of not testing cmd/).

## Out of Scope

- Interactive `--base` picker via TUI (a flag is sufficient)
- Preventing circular scaffolding (template A scaffolded from template B that was
  scaffolded from A) — not a real risk since `Scaffold` always clears `extends`
