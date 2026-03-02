# Validate That Registered Paths Are Git Repositories

## Status
COMPLETE

## Summary

Added `IsRepo(path string) bool` to `internal/git/worktree.go` using `git rev-parse --git-dir`,
which correctly handles both regular repos and git worktrees. Updated `cmd/config/repo/add.go`
to replace the naive `.git` directory check with `IsRepo` and a `huh` warn-and-confirm prompt.
Updated `cmd/init.go` with the same `IsRepo` check in the path-validation branch. Added three
tests in `internal/git/worktree_test.go` covering a valid repo, a plain directory, and a
git worktree (`.git` file). All tests pass.

## Overview

`repolab init` and `repolab config repo add` check that a path exists (`os.Stat`) but do
not verify it is a git repository. Registering a non-git directory (e.g. a plain project
folder, a typo in the path) passes silently and only fails at `lab create` time with an
opaque git error:

```
git worktree add failed: exit status 128
fatal: not a git repository (or any of the parent directories): .git
```

`cmd/config/repo/add.go` already has a `// TODO: check if valid git repo` comment,
indicating this was a known gap.

## What Needs to Change

### `internal/git/` — new `IsRepo(path string) bool` helper

```go
// IsRepo reports whether path is the root of a git repository (has a .git entry).
func IsRepo(path string) bool {
    cmd := exec.Command("git", "-C", path, "rev-parse", "--git-dir")
    return cmd.Run() == nil
}
```

Using `git rev-parse --git-dir` correctly handles both regular repos (`.git` directory)
and git worktrees (`.git` file pointing to the real git dir).

### `cmd/config/repo/add.go`

Replace the existing `// TODO` comment with a real check. Mirror the pattern already
used for path existence: warn and offer to add anyway rather than hard-blocking, to
allow registering repos that aren't mounted yet:

```go
if !igit.IsRepo(repoPath) {
    fmt.Printf("  Warning: %s does not appear to be a git repository\n", repoPath)
    var confirmed bool
    if err := huh.NewForm(huh.NewGroup(
        huh.NewConfirm().Title("Add it anyway?").Value(&confirmed),
    )).Run(); err != nil {
        return err
    }
    if !confirmed {
        return nil
    }
}
```

### `cmd/init.go`

After the path-existence check, add the same `IsRepo` check using the same warn-and-confirm
pattern:

```go
if _, err := os.Stat(repoPath); os.IsNotExist(err) {
    // existing path-not-found warning ...
} else if !igit.IsRepo(repoPath) {
    // new git-repo warning ...
}
```

Also replace the manual `~/` expansion in `cmd/init.go` (the `labsDir[:2] == "~/"` check)
with `config.expandHome` or the same helper used in `config.loadFrom`. The current manual
approach doesn't handle edge cases like `~` alone with no trailing `/`.

## Tests

Add to `internal/git/worktree_test.go` (or a new `internal/git/validate_test.go`):

**`TestIsRepo_ValidRepo`** — `t.TempDir()`, run `git init`, assert `IsRepo` returns true.

**`TestIsRepo_NotARepo`** — `t.TempDir()` with no git init, assert `IsRepo` returns false.

**`TestIsRepo_Worktree`** — create a worktree from a real repo; assert `IsRepo` returns
true for the worktree directory (which has a `.git` file, not a `.git` directory).

## Out of Scope

- Validating that the repo's default branch is accessible or that it has commits
- Re-validating all registered repos at `lab create` time (that would slow down creation
  for large repo lists; the point-of-registration check is sufficient)
