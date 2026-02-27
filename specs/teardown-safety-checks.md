# Teardown Safety Checks

## Status
**COMPLETE** — implemented 2026-02-27

### What was done
- `internal/git/status.go` — all five helper functions + `WorktreeStatus` type + `CheckWorktree` aggregator
- `internal/git/status_test.go` — unit tests for pure parse helpers (`parsePortelain`, `parseCommitLines`, `IsClean`)
- `internal/lab/lab.go` — `CheckTeardownSafety`, `ErrUnsafeWorktrees`, `Force` field on `TeardownOptions` and `RemoveRepoOptions`, safety guards in `Teardown` and `RemoveRepo`
- `cmd/lab/teardown.go` — `--force`/`-f` flag; catches `*ErrUnsafeWorktrees`, renders per-repo warnings via shared `renderWorktreeWarnings`, re-prompts before continuing
- `cmd/lab/remove_repo.go` — same treatment; data-loss confirm replaces generic confirm when warnings exist

### Notes on implementation
- Parse helpers (`parsePortelain`, `parseCommitLines`) are unexported; tests cover them directly without subprocess calls
- `renderWorktreeWarnings` lives in `cmd/lab/teardown.go` and is shared with `remove_repo.go` (same package)

## Goal
Before removing a repo's worktree during `lab teardown` or `lab remove-repo`, detect and warn
the user about work that would be silently discarded:

1. **Uncommitted changes** — staged or unstaged changes exist in the worktree
2. **Unpublished branch** — the lab branch has never been pushed to any remote
3. **Unmerged commits** — the lab branch has commits not present in the default remote branch
   (e.g. `origin/main`)
4. **Out-of-date branch** — the remote tracking branch has commits that were never pulled
   (i.e. the worktree is behind its upstream)

When any warning is found the teardown/remove-repo prompts the user before continuing.
A `--force` flag skips all checks and proceeds immediately.

---

## New git helper functions — `internal/git/`

Add to `internal/git/worktree.go` (or a new `internal/git/status.go`):

### `HasUncommittedChanges(worktreePath string) (bool, error)`
Runs `git status --porcelain` inside the worktree directory.
Non-empty output → `true`.

```go
func HasUncommittedChanges(worktreePath string) (bool, error) {
    cmd := exec.Command("git", "-C", worktreePath, "status", "--porcelain")
    out, err := cmd.Output()
    if err != nil {
        return false, fmt.Errorf("git status failed in %s: %w", worktreePath, err)
    }
    return len(strings.TrimSpace(string(out))) > 0, nil
}
```

### `HasUpstream(repoPath, branch string) (bool, error)`
Checks whether `branch` has a remote tracking ref configured.

```go
func HasUpstream(repoPath, branch string) (bool, error) {
    cmd := exec.Command("git", "-C", repoPath, "rev-parse", "--abbrev-ref",
        branch+"@{upstream}")
    err := cmd.Run()
    if err != nil {
        // exit 128 = no upstream configured
        return false, nil
    }
    return true, nil
}
```

### `DefaultRemoteBranch(repoPath string) string`
Returns the default remote branch (e.g. `origin/main`), falling back to `"origin/main"`.

```go
func DefaultRemoteBranch(repoPath string) string {
    cmd := exec.Command("git", "-C", repoPath, "symbolic-ref",
        "--short", "refs/remotes/origin/HEAD")
    out, err := cmd.Output()
    if err != nil {
        return "origin/main"
    }
    return strings.TrimSpace(string(out))
}
```

### `UnmergedCommits(repoPath, branch, baseBranch string) ([]string, error)`
Returns one-line summaries of commits on `branch` not reachable from `baseBranch`.
Empty slice → fully merged.

```go
func UnmergedCommits(repoPath, branch, baseBranch string) ([]string, error) {
    cmd := exec.Command("git", "-C", repoPath, "log", "--oneline",
        baseBranch+".."+branch)
    out, err := cmd.Output()
    if err != nil {
        return nil, fmt.Errorf("git log failed: %w", err)
    }
    lines := strings.Split(strings.TrimSpace(string(out)), "\n")
    if len(lines) == 1 && lines[0] == "" {
        return nil, nil
    }
    return lines, nil
}
```

### `OutOfDateCommits(repoPath, branch string) ([]string, error)`
Returns commits present in the upstream that are not in `branch` (i.e. the branch is behind).
Returns nil if no upstream is configured (not an error — upstream absence is reported separately).

```go
func OutOfDateCommits(repoPath, branch string) ([]string, error) {
    hasUp, err := HasUpstream(repoPath, branch)
    if err != nil || !hasUp {
        return nil, err
    }
    cmd := exec.Command("git", "-C", repoPath, "log", "--oneline",
        branch+".."+branch+"@{upstream}")
    out, err := cmd.Output()
    if err != nil {
        return nil, fmt.Errorf("git log failed: %w", err)
    }
    lines := strings.Split(strings.TrimSpace(string(out)), "\n")
    if len(lines) == 1 && lines[0] == "" {
        return nil, nil
    }
    return lines, nil
}
```

---

## Aggregation type — `internal/git/`

```go
// WorktreeStatus summarises potential data-loss conditions for one worktree.
type WorktreeStatus struct {
    RepoName         string
    UncommittedFiles bool
    NoUpstream       bool
    UnmergedCommits  []string // one-line git log entries
    OutOfDateCommits []string // one-line git log entries
}

// IsClean returns true when no warnings apply.
func (w WorktreeStatus) IsClean() bool {
    return !w.UncommittedFiles && !w.NoUpstream &&
        len(w.UnmergedCommits) == 0 && len(w.OutOfDateCommits) == 0
}

// CheckWorktree runs all safety checks for a single worktree and returns its status.
// worktreePath is the absolute path to the checked-out worktree directory.
// repoPath is the source repository root.
// branch is the lab branch name.
func CheckWorktree(repoPath, worktreePath, branch string) (WorktreeStatus, error) {
    s := WorktreeStatus{RepoName: RepoName(repoPath)}

    var err error
    s.UncommittedFiles, err = HasUncommittedChanges(worktreePath)
    if err != nil {
        return s, err
    }

    hasUp, err := HasUpstream(repoPath, branch)
    if err != nil {
        return s, err
    }
    s.NoUpstream = !hasUp

    base := DefaultRemoteBranch(repoPath)
    s.UnmergedCommits, err = UnmergedCommits(repoPath, branch, base)
    if err != nil {
        return s, err
    }

    s.OutOfDateCommits, err = OutOfDateCommits(repoPath, branch)
    if err != nil {
        return s, err
    }

    return s, nil
}
```

---

## Lab-layer integration — `internal/lab/lab.go`

Add a helper that runs checks across all repos in a lab:

```go
// CheckTeardownSafety inspects each repo's worktree for uncommitted work,
// unpublished branches, unmerged commits, and out-of-date state.
// It returns one WorktreeStatus per repo; callers can test IsClean() on each.
func CheckTeardownSafety(labDir string, repos []RepoState) ([]igit.WorktreeStatus, error) {
    var statuses []igit.WorktreeStatus
    for _, repo := range repos {
        worktreeAbsPath := filepath.Join(labDir, repo.WorktreePath)
        s, err := igit.CheckWorktree(repo.Path, worktreeAbsPath, repo.Branch)
        if err != nil {
            return nil, fmt.Errorf("checking %s: %w", repo.Name, err)
        }
        statuses = append(statuses, s)
    }
    return statuses, nil
}
```

Update `TeardownOptions` and `RemoveRepoOptions` to include a `Force bool` field.

In `Teardown` and `RemoveRepo`, call `CheckTeardownSafety` before removing anything.
Return the statuses via an error sentinel so the cmd layer can render them and prompt:

```go
// ErrUnsafeWorktrees is returned when safety checks find potential data loss.
// The Statuses field contains per-repo details.
type ErrUnsafeWorktrees struct {
    Statuses []igit.WorktreeStatus
}

func (e *ErrUnsafeWorktrees) Error() string {
    return "one or more worktrees have uncommitted or unmerged work"
}
```

Teardown guard (add before the main removal loop):

```go
if !opts.Force {
    statuses, err := CheckTeardownSafety(labDir, state.Repos)
    if err != nil {
        return fmt.Errorf("safety check failed: %w", err)
    }
    var dirty []igit.WorktreeStatus
    for _, s := range statuses {
        if !s.IsClean() {
            dirty = append(dirty, s)
        }
    }
    if len(dirty) > 0 {
        return &ErrUnsafeWorktrees{Statuses: dirty}
    }
}
```

The same guard belongs in `RemoveRepo`, scoped to only the repos being removed.

---

## CLI changes — `cmd/lab/`

### `--force` flag

Add `--force` / `-f` to both `teardownCmd` and `removeRepoCmd`:

```go
teardownCmd.Flags().BoolVarP(&forceFlag, "force", "f", false,
    "Skip safety checks and remove worktrees even if work may be lost")
```

Pass `Force: forceFlag` into the options structs.

### Warning display (`cmd/lab/teardown.go` and `cmd/lab/remove_repo.go`)

When `Teardown` or `RemoveRepo` returns an `*ErrUnsafeWorktrees`, render a per-repo
warning table before re-prompting the user:

```
Warning: the following worktrees have unresolved work:

  repo-a
    ✗ uncommitted changes
    ✗ branch has no upstream (never pushed)
    ✗ 3 unmerged commits ahead of origin/main:
        abc1234 add feature X
        def5678 wip: refactor Y
        fed9876 fix Z

  repo-b
    ✗ 2 commits on upstream not yet pulled:
        111aaaa remote teammate commit
        222bbbb another upstream change

Proceeding will permanently discard this work.
```

After displaying warnings, prompt a second confirmation:

```go
huh.NewConfirm().
    Title("Proceed anyway and discard unmerged work?").
    Value(&forceConfirmed)
```

If the user declines, abort with `"Aborted."`. If confirmed, re-run the operation with
`Force: true`.

---

## Unit tests — `internal/git/`

The safety-check functions deal entirely with pure string parsing (after the `exec.Command`
call). Test the parsing logic by injecting fake command output:

- `TestHasUncommittedChanges_clean` — empty `git status --porcelain` output → `false`
- `TestHasUncommittedChanges_dirty` — `" M file.go\n?? new.go\n"` → `true`
- `TestUnmergedCommits_empty` — empty log output → nil slice
- `TestUnmergedCommits_commits` — two log lines → two-element slice
- `TestOutOfDateCommits_noUpstream` — `HasUpstream` = false → nil, no error
- `TestWorktreeStatus_IsClean` — zero-value struct → `true`; any field set → `false`

Follow the existing pattern in `internal/git/worktree_test.go` (pure string helpers,
no subprocess calls in tests).

---

## Key Files

| File | Change |
|---|---|
| `internal/git/status.go` | New file — all five helper functions + `WorktreeStatus` type |
| `internal/git/status_test.go` | New file — unit tests for pure-parse helpers |
| `internal/lab/lab.go` | `CheckTeardownSafety`, `ErrUnsafeWorktrees`, guard in `Teardown` + `RemoveRepo` |
| `cmd/lab/teardown.go` | `--force` flag; catch `*ErrUnsafeWorktrees`, render warnings, re-prompt |
| `cmd/lab/remove_repo.go` | Same as teardown.go treatment |

---

## Notes

- Errors from safety-check commands (e.g. git not reachable, detached HEAD) should be
  surfaced clearly rather than silently treated as clean. Fail loudly; `--force` bypasses.
- `DefaultRemoteBranch` may fail when the repo has no `origin` remote at all (e.g. a
  local-only repo). In that case treat unmerged-commit check as N/A (skip gracefully).
- `HasUpstream` and `OutOfDateCommits` require network access only if a `git fetch` were
  issued. These commands purely inspect the local ref store — no fetch is triggered.
  The user's local fetch state may be stale, which is acceptable; this feature is a
  best-effort safety net, not a guarantee.
- `--force` should be documented in the help text with a clear warning about data loss.
- The `remove-repo` command already has a confirmation step. When warnings exist, a
  second confirmation (worded around data loss) replaces — not supplements — the existing
  generic "are you sure?" prompt to avoid prompt fatigue.
