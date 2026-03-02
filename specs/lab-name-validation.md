# Lab Name Validation

## Status
DONE

## Summary

Added `ValidateLabName(name string) error` to `internal/git/worktree.go`. Validates that
the name is non-empty, matches `^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`, does not contain `..`, and
does not end in `.lock`. Table-driven tests added to `internal/git/worktree_test.go`.
Updated `cmd/lab/create.go` to call `igit.ValidateLabName` in place of the bare empty
check, covering both the CLI-arg and TUI-input paths.

## Overview

Lab names are only checked for being non-empty. Git branch names forbid spaces and
several special characters (`..`, `~`, `^`, `:`, `?`, `*`, `[`, `\`, control characters,
trailing `.lock`, etc.). A name like `"my lab"` or `"fix/thing"` produces a cryptic git
error at creation time rather than a clear user-facing message:

```
git worktree add failed: exit status 128
fatal: 'repolab/my lab/repo' is not a valid branch name
```

The validation also needs to apply to `config repo add`, `init`'s repo-path loop, and
anywhere else a lab name is accepted as CLI input.

## What Needs to Change

### `internal/git/worktree.go` (or a new `internal/git/validate.go`)

Add a `ValidateLabName(name string) error` function. A safe subset of allowed characters
that covers all common use cases:

```go
var validLabName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

func ValidateLabName(name string) error {
    if name == "" {
        return fmt.Errorf("lab name cannot be empty")
    }
    if !validLabName.MatchString(name) {
        return fmt.Errorf(
            "lab name %q contains invalid characters; use letters, digits, hyphens, underscores, and dots only",
            name,
        )
    }
    if strings.HasSuffix(name, ".lock") {
        return fmt.Errorf("lab name cannot end in '.lock'")
    }
    return nil
}
```

Rationale for the chosen set: alphanumeric, `-`, `_`, `.` are all valid in git branch
name components. Forward slash is excluded because it is the separator used in the
`repolab/<lab>/<repo>` pattern.

### `cmd/lab/create.go`

Call `igit.ValidateLabName(labName)` immediately after the name is determined (both the
CLI-arg path and the TUI-input path), before any further processing:

```go
if err := igit.ValidateLabName(labName); err != nil {
    return err
}
```

### `cmd/init.go`

The init command does not accept a lab name, so no change is needed there. However, the
pattern for the labs-dir input could also benefit from `~` expansion consistency (see the
separate `init` spec).

## Tests

Add to `internal/git/worktree_test.go` (or `validate_test.go`):

**`TestValidateLabName`** — table-driven:

| input | expectation |
|---|---|
| `"auth-fix"` | valid |
| `"feature.1"` | valid |
| `"my_lab"` | valid |
| `""` | error |
| `"my lab"` | error (space) |
| `"fix/thing"` | error (slash) |
| `"a..b"` | error (double dot) |
| `"name.lock"` | error (`.lock` suffix) |
| `"HEAD"` | valid (not a reserved word in this context — git only reserves it at the ref level) |

## Out of Scope

- Validating repo names (derived from the repo path base name — not user-supplied)
- Normalising names automatically (e.g. replacing spaces with hyphens) — prefer erroring
  with a clear message so the user makes an explicit choice
