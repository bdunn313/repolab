# Unit Tests for `internal/lab/lab.go` Core Logic

## Status
DONE

## Summary

Added `internal/lab/lab_test.go` with 6 new tests covering `Teardown`, `AddRepo`, and
`RemoveRepo` core behaviours (the `Create` happy-path and rollback tests already existed
in `create_test.go`):

- **`TestTeardown_CleanLab_RemovesEverything`** — creates a lab from a repo with a bare
  remote, pushes the lab branch (so the safety check sees it as clean), then calls
  `Teardown` without `--force`. Asserts nil error, lab directory gone, source repo back
  to 1 worktree.
- **`TestTeardown_DirtyWorktree_ReturnsErrUnsafe`** — creates a lab with remote, pushes
  the branch, writes an uncommitted file, then calls `Teardown` without `--force`.
  Asserts `*ErrUnsafeWorktrees` returned and lab directory preserved.
- **`TestTeardown_Force_RemovesDespiteDirty`** — same dirty setup but `Force: true`.
  Asserts nil error and lab directory gone.
- **`TestAddRepo_SingleEnv_AppendsRepo`** — creates a single-repo lab then calls
  `AddRepo` with a second repo. Asserts state has 2 repos, correct branch name, correct
  `WorktreePath` prefix, worktree exists on disk, and source repo shows 2 worktrees.
- **`TestRemoveRepo_Clean_RemovesWorktreeAndBranch`** — creates a two-repo lab then
  calls `RemoveRepo` (Force). Asserts state has 1 repo, worktree dir gone, source repo
  back to 1 worktree.
- **`TestRemoveRepo_Dirty_ReturnsErrUnsafe`** — creates a lab with remote, pushes
  branch, writes dirty file, calls `RemoveRepo` without force. Asserts
  `*ErrUnsafeWorktrees` and state unchanged.

A `makeRepoWithRemote` helper was added to `lab_test.go` to set up repos with a bare
remote and `origin/main` pushed — this is required for safety-check tests because
`igit.UnmergedCommits` runs `git log origin/main..branch` which errors if origin/main
doesn't exist. All existing tests continue to pass.

## Overview

`internal/lab/lab.go` is the most complex file in the codebase and the most frequently
modified (5 commits). It contains two creation modes, rollback logic, safety check
orchestration, and add/remove operations. It has **no direct unit tests**:

- `internal/lab/state_test.go` — covers only YAML serialisation
- `internal/lab/postinit_test.go` — covers only the `runPostInit` helper
- `internal/lab/lab.go` core functions (`Create`, `Teardown`, `AddRepo`, `RemoveRepo`) —
  zero coverage

This gap means the mode-switching logic, error paths, rollback behaviour, and multi-env
handling are exercised only indirectly (or not at all).

## What Needs to Change

Add `internal/lab/lab_test.go` (or split into `create_test.go`, `teardown_test.go`, etc.)
covering the following behaviours. All tests should use `t.TempDir()` and real git repos
where possible; use a mock/stub for scenarios that need controlled failure.

### `Create` — happy path (single-env)

**`TestCreate_SingleEnv_WritesStateAndWorktrees`**

Setup: `git init` two bare repos in `t.TempDir()`.

Assert:
- Returns a non-empty `labDir`
- `.repolab.yml` exists and round-trips to a valid `State`
- `State.Repos` has two entries with correct `Name`, `Branch` (`repolab/<lab>/<repo>`),
  and `WorktreePath`
- `State.WorktreeDir` matches the template's `WorktreeDir`
- `git worktree list` in each source repo shows the new worktree

### `Create` — happy path (multi-env)

**`TestCreate_MultiEnv_CreatesOneWorktreePerEnvPerRepo`**

Setup: two environments, one repo.

Assert:
- `State.Repos` has two entries (one per env) with `Environment` set
- `State.Environments` contains both environment names (once the state field is added per
  the `fix-add-repo-multi-env` spec)
- Branches use `EnvBranchName` pattern: `repolab/<lab>/<env>/<repo>`

### `Create` — error rollback

**`TestCreate_RollsBackOnWorktreeFailure`**

Setup: one real repo and one path that is not a git repo (so the second `AddWorktree`
call fails).

Assert:
- `Create` returns a non-nil error
- The lab directory does not exist after the error
- The first repo's worktree list shows no dangling entries (requires the rollback fix from
  `fix-create-rollback.md` to pass)

### `Teardown` — clean lab

**`TestTeardown_CleanLab_RemovesEverything`**

Setup: create a real lab with one repo and no uncommitted changes.

Assert:
- `Teardown` returns nil
- Lab directory does not exist
- Source repo shows no worktrees for the lab branch
- Branch `repolab/<lab>/<repo>` no longer exists in the source repo

### `Teardown` — dirty worktree blocked by safety check

**`TestTeardown_DirtyWorktree_ReturnsErrUnsafe`**

Setup: create a lab, write an uncommitted file to the worktree.

Assert:
- `Teardown` (without force) returns `*ErrUnsafeWorktrees`
- Lab directory still exists (state preserved)

### `Teardown` — dirty worktree forced

**`TestTeardown_Force_RemovesDespiteDirty`**

Same setup; `TeardownOptions{Force: true}`.

Assert: returns nil, lab directory gone.

### `AddRepo` — single-env

**`TestAddRepo_SingleEnv_AppendsRepo`**

Setup: existing single-env lab state; new repo path.

Assert:
- State has one new `RepoState` entry
- `WorktreePath` is under the expected `worktreeDir`
- Branch uses `BranchName` pattern

### `RemoveRepo` — clean worktree

**`TestRemoveRepo_Clean_RemovesWorktreeAndBranch`**

Assert: repo removed from state, worktree and branch gone from source repo.

### `RemoveRepo` — dirty, blocked

**`TestRemoveRepo_Dirty_ReturnsErrUnsafe`**

Assert: error returned, state file unchanged.

## Notes on Test Architecture

Prefer real git repos over mocks where feasible — `t.TempDir()` + `git init` + `git
commit --allow-empty` is enough to get a valid repo without external state. The
`internal/git/status_test.go` already uses this pattern.

If injecting fake git is needed for controlled failure scenarios, consider adding a
package-level `var addWorktreeFn = igit.AddWorktree` variable so tests can substitute a
failing implementation without changing the public API.

## Out of Scope

- Testing `List` — it is a thin directory scanner over `ReadState`, which is already tested
- Testing `CheckTeardownSafety` directly — it delegates entirely to `igit.CheckWorktree`,
  which is tested in `internal/git/status_test.go`
