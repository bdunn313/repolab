# Lab Repo Management Commands

## Status
**IMPLEMENTED** — 2026-02-27

### Completed
- `internal/hooks/hooks.go` — added `EventPostAddRepo` and `EventPostRemoveRepo` constants
- `internal/lab/state.go` — added `WorktreeDir` field (`yaml:"worktree_dir,omitempty"`) to `State` struct
- `internal/lab/lab.go` — `Create` now persists `WorktreeDir` from the template; added `AddRepo(AddRepoOptions)` and `RemoveRepo(RemoveRepoOptions)` with worktree creation/deletion, state updates, and hook calls
- `cmd/lab/add_repo.go` — `repolab lab add-repo <lab-name>`: loads state, filters already-included repos, presents huh multi-select of available registered repos, runs AddRepo; prints staleness warning after success
- `cmd/lab/remove_repo.go` — `repolab lab remove-repo <lab-name>`: loads state, presents huh multi-select of current repos with destructive-action confirmation, runs RemoveRepo; prints staleness warning after success
- `cmd/lab/repos.go` — `repolab lab repos <lab-name>`: reads `.repolab.yml` and prints repo state as a lipgloss table (name, worktree path, branch)
- `cmd/lab/lab.go` — registers `addRepoCmd`, `removeRepoCmd`, and `reposCmd`
- `internal/template/templates/multi-repo/AGENTS.md` — added note under `## Repos` that the list reflects creation time and `repolab lab repos` is authoritative
- Builds cleanly; all `./internal/...` tests pass

### Remaining / Future Work

#### Possible future: sentinel-managed sections

Option 3 from the original analysis (wrapping repo-list blocks in comment markers and
a `repolab lab sync-artifacts` command) remains viable if the staleness note proves
insufficient for users. The `repolab lab repos` command (option 4, now implemented)
composes well with this — both can coexist.

## Goal
Allow users to evolve a lab's repo set without tearing it down and recreating it.

## Commands to Add

### `repolab lab add-repo <lab-name>`
1. Load the lab's `.repolab.yml` state
2. Present a `huh` multi-select of registered repos **not already in the lab**
3. For each selected repo:
   - Compute worktree path (`<worktree_dir>/<repo-name>` relative to lab dir)
   - Run `git -C <repo-path> worktree add -b repolab/<lab>/<repo> <abs-path> HEAD`
   - Append a new `RepoState` entry to the lab's state file
4. Run a `post-add-repo` hook (stub it for now, consistent with existing hook stubs)
5. Print success

### `repolab lab remove-repo <lab-name>`
1. Load the lab's `.repolab.yml` state
2. Present a `huh` multi-select of repos currently in the lab
3. Confirm removal (destructive — removes worktree and branch)
4. For each selected repo:
   - `git -C <repo-path> worktree remove --force <abs-worktree-path>`
   - `git -C <repo-path> branch -D <branch>`
   - Remove the entry from state's `repos` slice
5. Write updated state file
6. Run a `post-remove-repo` hook stub

## Key Files

- `cmd/lab/lab.go` — register the two new subcommands
- `cmd/lab/add_repo.go` — new file
- `cmd/lab/remove_repo.go` — new file
- `internal/lab/lab.go` — add `AddRepo(labDir, repoPath string)` and `RemoveRepo(labDir, repoName string)` functions
- `internal/lab/state.go` — already has `ReadState`/`WriteState`; no changes needed
- `internal/hooks/hooks.go` — add `EventPostAddRepo` and `EventPostRemoveRepo` constants

## Notes
- The template's `worktree_dir` is stored in `.repolab.tpl.yml` but NOT currently persisted in the lab state file. Consider adding a `WorktreeDir` field to `State` so `add-repo` knows where to place new worktrees without re-reading the template.
- If a registered repo is already in the lab, filter it out of the add-repo selector.
- If the worktree dir doesn't exist yet (e.g. for edge-case templates), create it.
