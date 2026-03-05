# Fix: `add-repo` Broken for Multi-Environment (A/B) Labs

## Status
DONE

### Summary
Added `Environments []string` to `State`, populated it during `Create` for multi-env
templates, and rewrote `AddRepo` to detect multi-env mode and create one worktree per
environment with correct `EnvBranchName` branches. The cmd output now notes when worktrees
were created across multiple environments. Three new tests cover state round-trip, single-env
omission, and the full multi-env AddRepo flow.

## Overview

`lab.AddRepo` assumes single-environment mode unconditionally. When called on a lab
created from a multi-environment template (e.g. `ab-test`), it:

1. Uses `igit.BranchName` instead of `igit.EnvBranchName` — wrong branch pattern
2. Creates **one** worktree instead of one per environment
3. Infers `worktreeDir` from `filepath.Dir(state.Repos[0].WorktreePath)`, which returns
   `env-a/repos` — placing the new repo only under env-a with no env-b counterpart

The result is a partially-wired repo: it appears in `.repolab.yml` once, has a worktree
only in env-a, and uses an incorrect branch name.

## Root Cause

`AddRepo` was written before multi-environment support existed and was never updated to
detect or handle the `RepoState.Environment` field. `State` also does not store which
environments a lab has — that information lives only in the template metadata, which is
not re-read after lab creation.

## What Needs to Change

### `internal/lab/state.go`

Persist the environment list in the lab state so `AddRepo` can reconstruct environments
without re-reading the template:

```go
type State struct {
    Name         string      `yaml:"name"`
    CreatedAt    time.Time   `yaml:"created_at"`
    Template     string      `yaml:"template"`
    WorktreeDir  string      `yaml:"worktree_dir,omitempty"`
    Environments []string    `yaml:"environments,omitempty"` // new field
    Repos        []RepoState `yaml:"repos"`
}
```

### `internal/lab/lab.go` — `Create`

Populate `State.Environments` from `opts.Template.Meta.Environments` when in multi-env
mode:

```go
if len(opts.Template.Meta.Environments) > 0 {
    for _, env := range opts.Template.Meta.Environments {
        state.Environments = append(state.Environments, env.Name)
        // ... existing worktree creation loop ...
    }
}
```

### `internal/lab/lab.go` — `AddRepo`

Detect multi-env mode from `state.Environments` and branch accordingly:

```go
if len(state.Environments) > 0 {
    // Multi-env: one worktree per environment
    for _, envName := range state.Environments {
        // Infer env worktree dir from existing repos in that environment
        envWorktreeDir := inferEnvWorktreeDir(state.Repos, envName)
        worktreeRelPath := filepath.Join(envWorktreeDir, name)
        worktreeAbsPath := filepath.Join(opts.LabDir, worktreeRelPath)
        branch := igit.EnvBranchName(state.Name, envName, name)

        if err := os.MkdirAll(filepath.Dir(worktreeAbsPath), 0o755); err != nil { ... }
        if err := igit.AddWorktree(opts.RepoPath, worktreeAbsPath, branch); err != nil { ... }

        state.Repos = append(state.Repos, RepoState{
            Name:         name,
            Path:         opts.RepoPath,
            WorktreePath: worktreeRelPath,
            Branch:       branch,
            Environment:  envName,
        })
    }
} else {
    // Single-env: existing behavior
    ...
}
```

Add a helper `inferEnvWorktreeDir(repos []RepoState, envName string) string` that scans
`repos` for an entry with `Environment == envName` and returns `filepath.Dir(repo.WorktreePath)`.

### `cmd/lab/add_repo.go`

Print an additional note when the lab is multi-env, telling the user that a worktree was
created in each environment.

## Tests

Add to `internal/lab/state_test.go`:

**`TestState_Environments_RoundTrip`** — write a `State` with `Environments: ["a", "b"]`,
read it back, assert the field is preserved.

Add to `internal/lab/` (new file `add_repo_test.go` or alongside `postinit_test.go`):

**`TestAddRepo_MultiEnv`** — set up a fake lab dir with a state file declaring two
environments (`a`, `b`) and one repo with two `RepoState` entries (one per env). Call
`AddRepo` with a second repo path. Assert that the returned state has four `RepoState`
entries (two repos × two envs) with correct `Environment` and `Branch` values (using
`EnvBranchName`).

Note: this test can mock git by having `AddWorktree` stubbed, or can use the table-driven
approach from `internal/git/worktree_test.go` to test the state logic separately from
the git calls.

## Out of Scope

- Changing the A/B environment set for an existing lab (add/remove environments)
- `remove-repo` in multi-env mode — the same gap exists but is lower priority as it
  should be caught by the test added here. File a follow-up if needed.
