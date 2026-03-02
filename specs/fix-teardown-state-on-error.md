# Fix: Teardown Destroys State File When Worktree Removal Fails

## Status
DONE

## Summary

Added `ErrTeardownIncomplete` error type in `internal/lab/lab.go`. Modified `Teardown`
to gate `os.RemoveAll(labDir)` on `len(errs) == 0 || opts.Force`: when worktree-removal
errors occur and `Force` is false, the function returns `&ErrTeardownIncomplete{Errs: errs}`
immediately, leaving the state file intact. When `Force` is true the existing best-effort
behaviour is preserved (lab dir removed regardless).

Updated `cmd/lab/teardown.go` to detect `*ErrTeardownIncomplete` and render a targeted
message pointing the user to retry or use `--force`. Also updated the `--force` flag
description to reflect the new dual purpose (skip safety checks AND bypass state
preservation).

Added `internal/lab/teardown_test.go` with:
- `TestTeardown_PreservesStateOnWorktreeError`: creates a real lab, gives the branch
  an upstream so safety checks pass, then makes `.git/worktrees` unwritable so
  `git worktree remove` fails. Asserts `ErrTeardownIncomplete` is returned and the
  state file still exists.
- `TestTeardown_Force_RemovesLabDir`: writes a state file pointing to a never-created
  worktree so removal fails, then asserts that `Force: true` still removes the lab dir.

## Overview

`lab.Teardown` collects worktree-removal errors into a slice but unconditionally removes
the lab directory (including `.repolab.yml`) afterward:

```go
var errs []error
for _, repo := range state.Repos {
    worktreeAbsPath := filepath.Join(labDir, repo.WorktreePath)
    if err := igit.RemoveWorktree(repo.Path, worktreeAbsPath); err != nil {
        errs = append(errs, ...)   // error recorded, loop continues
    }
    if err := igit.DeleteBranch(repo.Path, repo.Branch); err != nil {
        errs = append(errs, ...)
    }
}

if err := os.RemoveAll(labDir); err != nil { // always runs, even after failures
    errs = append(errs, ...)
}
```

When a `RemoveWorktree` call fails (stale lock, permission issue, lost reference), the
source repo is left with a dangling worktree entry **and** the state file is gone. The
user cannot retry teardown because `.repolab.yml` no longer exists, and there is no
diagnostic pointing them toward `git worktree prune`.

## What Needs to Change

### `internal/lab/lab.go` — `Teardown`

Abort before removing the lab directory if any worktree-removal error occurred. Return
the errors so the user can investigate and retry:

```go
var errs []error
for _, repo := range state.Repos {
    worktreeAbsPath := filepath.Join(labDir, repo.WorktreePath)
    if err := igit.RemoveWorktree(repo.Path, worktreeAbsPath); err != nil {
        errs = append(errs, fmt.Errorf("removing worktree %s: %w", repo.Name, err))
    }
    if err := igit.DeleteBranch(repo.Path, repo.Branch); err != nil {
        errs = append(errs, fmt.Errorf("deleting branch %s: %w", repo.Branch, err))
    }
}

if len(errs) > 0 {
    // State file is preserved — user can inspect and retry or use --force.
    return fmt.Errorf("teardown incomplete; run with --force to remove anyway: %w",
        errors.Join(errs...))
}

if err := os.RemoveAll(labDir); err != nil {
    return fmt.Errorf("removing lab directory: %w", err)
}
```

### `cmd/lab/teardown.go`

When the returned error is **not** an `*ErrUnsafeWorktrees` (i.e. a worktree-removal
failure rather than a safety check failure), display a targeted message:

```
Error: teardown incomplete — one or more worktrees could not be removed.
The lab state file has been preserved. You can:
  • Resolve the issue and retry: repolab lab teardown <name>
  • Force removal (may leave dangling git worktree entries): repolab lab teardown <name> --force
```

### `ilab.TeardownOptions` — `Force` flag behaviour

When `Force: true`, keep the best-effort loop (collect errors, still remove lab dir at the
end). This preserves the escape hatch for cases where the worktree path is permanently
inaccessible.

### `internal/lab/lab.go` — `RemoveRepo`

Apply the same abort-on-error-before-state-write pattern: if any `RemoveWorktree` call
fails, return errors immediately without writing the updated state.

## Tests

Add to `internal/lab/create_test.go` or a new `teardown_test.go`:

**`TestTeardown_PreservesStateOnWorktreeError`** — set up a lab state file in a temp dir.
Inject a failing `RemoveWorktree` (or use a worktree path that doesn't exist in a real
repo). Assert that after `Teardown` returns an error, the `.repolab.yml` file still exists.

**`TestTeardown_Force_RemovesLabDir`** — same setup with `Force: true`. Assert that
`.repolab.yml` is gone even though `RemoveWorktree` failed.

## Out of Scope

- A recovery command (`repolab lab recover`) to clean up dangling state — useful future
  work but out of scope here.
- `git worktree prune` automation — not repolab's responsibility.
