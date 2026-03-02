# Fix: Partial Worktree Creation Leaves Orphaned Git Worktrees

## Status
DONE

## Summary

Added a `worktreeRecord` tracking slice and `cleanupAll` closure to `Create` in
`internal/lab/lab.go`. On any `AddWorktree` failure, `cleanupAll` removes all
previously-created worktrees and branches before deleting the lab directory, ensuring no
dangling git worktree entries remain in source repos. The same closure is now called when
template rendering or state-write fails after all worktrees are created. Applied to both
the single-env and multi-env loops. Rollback errors are printed to stderr so the original
error is always returned to the caller.

Added `internal/lab/create_test.go` with:
- `TestCreate_SingleEnv_WritesStateAndWorktrees` — happy path: two real git repos, verifies
  state file, branch naming, and `git worktree list` entries in each source repo.
- `TestCreate_RollsBackWorktreesOnFailure` — uses one real repo + one non-git directory;
  asserts error is returned, lab dir is gone, and `git worktree list` on repo1 shows only
  the HEAD worktree (no dangling entries).

## Overview

In `lab.Create`, when `igit.AddWorktree` fails for repo N (after repos 1..N-1 have been
created successfully), the error handler only removes the lab directory:

```go
if err := igit.AddWorktree(repoPath, worktreeAbsPath, branch); err != nil {
    _ = os.RemoveAll(labDir)   // cleans lab dir only
    return "", fmt.Errorf("creating worktree for %s: %w", name, err)
}
```

The already-created worktrees in repos 1..N-1 are not removed. Each source repo's
`.git/worktrees/` still references the now-deleted path. This produces:

- `git worktree list` showing dangling entries in the affected repos
- A stale lock until `git worktree prune` is run manually
- No indication to the user that cleanup is needed

The same gap exists in multi-env mode where the inner loop iterates `env × repo`.

## What Needs to Change

### `internal/lab/lab.go` — `Create`

Accumulate successfully-created `(repoPath, worktreePath, branch)` tuples. On any
`AddWorktree` failure, roll back all previously created worktrees before removing the
lab directory:

```go
type worktreeRecord struct {
    repoPath, worktreePath, branch string
}
var created []worktreeRecord

cleanupAll := func() {
    for _, w := range created {
        _ = igit.RemoveWorktree(w.repoPath, w.worktreePath)
        _ = igit.DeleteBranch(w.repoPath, w.branch)
    }
    _ = os.RemoveAll(labDir)
}

// In the worktree creation loop:
if err := igit.AddWorktree(repoPath, worktreeAbsPath, branch); err != nil {
    cleanupAll()
    return "", fmt.Errorf("creating worktree for %s: %w", name, err)
}
created = append(created, worktreeRecord{repoPath, worktreeAbsPath, branch})
```

Apply the same pattern to the multi-env loop.

Rollback errors from `RemoveWorktree`/`DeleteBranch` should be logged to stderr (not
returned), so the original error is always the one returned to the caller.

### `internal/lab/lab.go` — `Create` (render and state-write failures)

The same `cleanupAll` closure should be called if template rendering or state-writing
fails after all worktrees have been created:

```go
if err := itemplate.Render(opts.Template, labDir, vars); err != nil {
    cleanupAll()
    return "", fmt.Errorf("rendering template: %w", err)
}
if err := WriteState(labDir, state); err != nil {
    cleanupAll()
    return "", fmt.Errorf("writing lab state: %w", err)
}
```

## Tests

Add to a new file `internal/lab/create_test.go` (or alongside `postinit_test.go`):

**`TestCreate_RollsBackWorktreesOnFailure`** — inject a fake `AddWorktree` that succeeds
for the first call and fails for the second. Assert that after `Create` returns an error,
the cleanup function was called for the first repo (i.e. `RemoveWorktree` was called once).

This test requires that the worktree operations be injectable (an interface or a function
variable). If the codebase avoids interfaces for git, test the behaviour using the
`worktreeRecord` slice directly by inspecting a captured rollback log.

Alternatively: integration test using real git repos in `t.TempDir()` — init two bare
repos, make the second one non-writable so `AddWorktree` fails, assert `git worktree list`
on the first repo shows no dangling entries after `Create` returns.

## Out of Scope

- Rollback of template rendering side effects (rendered files are inside `labDir`, which
  `os.RemoveAll` already removes)
- `AddRepo` rollback — it creates one worktree per call; failure leaves no previously
  created worktrees to clean up (single-env path)
