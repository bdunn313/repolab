# Configurable Branch Naming

## Problem

Branch names are hardcoded to `repolab/<lab>/<repo>` (single-env) and `repolab/<lab>/<env>/<repo>` (multi-env). This is:

1. **Not semantic** — branches don't convey intent (feature, fix, spike, etc.)
2. **Tool-branded** — the `repolab/` prefix is meaningless outside the tool and clutters branch listings
3. **Not configurable** — users can't align branches with team conventions (Jira tickets, PR conventions, etc.)

## Goal

Let users configure a branch naming pattern so that all repos in a lab share a consistent, meaningful branch name. Examples:

- `feat/JIRA-1234` — ticket-based, same branch across all repos
- `fix/payment-bug` — descriptive, same branch across all repos
- `spike/my-lab/repo-a` — lab-scoped with a prefix

The branch name should be **the same across all repos in a lab** by default, enabling easy cross-repo tracking. Per-repo suffixes should be opt-in, not the default.

## Design

### Branch name template

A new config field `branch_format` holds a Go `text/template` string. It is evaluated per-repo with the same `Vars` context already available to file templates.

**Default value:** `{{.LabName}}`

This is a deliberate departure from the current `repolab/<lab>/<repo>` scheme — a bare lab name is the simplest useful default and avoids the tool-branded prefix.

**Config example (`~/.config/repolab/config.toml`):**

```toml
branch_format = "feat/{{.LabName}}"
```

**Available template variables (from existing `template.Vars`):**

| Variable | Value |
|---|---|
| `{{.LabName}}` | Lab name |
| `{{.Date}}` | Creation date (YYYY-MM-DD) |
| `{{.RepoName}}` | Current repo's short name |
| `{{.EnvName}}` | Environment name (empty for single-env labs) |
| Custom vars | Any key from `--var key=value` flags |

Note: `RepoName` and `EnvName` are new additions to the template context for branch naming. They are not needed by file templates today but are harmless to add.

**Examples with different formats:**

| `branch_format` | Single-env result | Multi-env (env=a) result |
|---|---|---|
| `feat/{{.LabName}}` | `feat/my-lab` | `feat/my-lab/a` |
| `fix/JIRA-1234` | `fix/JIRA-1234` | `fix/JIRA-1234/a` |
| `{{.LabName}}/{{.RepoName}}` | `my-lab/repo-a` | `my-lab/a/repo-a` |
| _(empty / default)_ | `my-lab` | `my-lab/a` |

### Multi-environment suffix

For multi-env (A/B) labs, the environment name is **always appended** as `/<env>` after the formatted branch name. This keeps the user-facing format simple (they don't need to think about envs) while maintaining uniqueness across environments.

### Per-lab override via `--branch` flag

`lab create` gains an optional `--branch` flag that overrides `branch_format` for that lab only. This lets users specify a one-off name without changing their global config:

```bash
repolab lab create my-lab --repos svc-a,svc-b --branch "fix/JIRA-1234"
```

This creates branch `fix/JIRA-1234` in both repos. The value is still processed as a Go template (so `--branch "feat/{{.LabName}}"` works), but a literal string is the expected common case.

The resolved branch format is stored in lab state so teardown knows what branches to clean up (branches are already stored per-repo in state — no change needed there).

### Config field

Add to `Config` struct in `internal/config/config.go`:

```go
type Config struct {
    LabsDir      string      `mapstructure:"labs_dir"`
    TemplatesDir string      `mapstructure:"templates_dir"`
    BranchFormat string      `mapstructure:"branch_format"`
    Repos        []RepoEntry `mapstructure:"repos"`
}
```

Default: `""` (empty string means use `{{.LabName}}`).

### State file

Add `branch_format` to `State` in `internal/lab/state.go` for auditability:

```yaml
name: my-lab
branch_format: "feat/{{.LabName}}"
repos:
  - name: svc-a
    branch: feat/my-lab    # resolved value, used by teardown
    ...
```

The resolved branch is already stored per-repo — `branch_format` is stored for human readability only. Teardown uses the per-repo `branch` field, not re-evaluation.

## Changes

### `internal/git/worktree.go`

- **Replace** `BranchName` and `EnvBranchName` with a single `FormatBranch(format, labName, repoName, envName string, customVars map[string]string) (string, error)` function.
- `FormatBranch` executes `format` as a `text/template` with a context struct. If `envName` is non-empty, it appends `/<envName>` to the result.
- Add `ValidateBranchName(branch string) error` — runs `git check-ref-format --branch <name>` to validate the resolved name before use.
- Remove `BranchName` and `EnvBranchName`.

### `internal/lab/lab.go`

- `Create` and `AddRepo`: resolve branch format from `CreateOptions.BranchFormat` (which comes from `--branch` flag or config), call `FormatBranch` instead of the old functions.
- `CreateOptions` gains a `BranchFormat string` field.

### `internal/lab/vars.go`

- `BuildVars`: use `FormatBranch` instead of `BranchName`/`EnvBranchName`.

### `internal/lab/state.go`

- `State` gains `BranchFormat string` field.

### `internal/config/config.go`

- `Config` gains `BranchFormat string` field with empty default.

### `cmd/lab/create.go`

- Add `--branch` flag to `lab create`.
- Resolution order: `--branch` flag > `config.BranchFormat` > default (`{{.LabName}}`).

### `cmd/init.go`

- Add optional `branch_format` prompt to the init form (advanced settings, can be skipped).

### Tests

- `internal/git/worktree_test.go`: Replace `TestBranchName`/`TestEnvBranchName` with `TestFormatBranch` covering template rendering, env suffix, custom vars, and validation errors.
- `internal/lab/vars_test.go`: Update to use new format-based naming.
- `internal/lab/create_test.go`: Update expected branch names; add case for custom `--branch` override.

## Migration

No migration needed. The old `repolab/<lab>/<repo>` branches live only in existing labs. Teardown reads branch names from per-repo state (`.repolab.yml`), so old labs tear down correctly regardless of the new naming scheme. New labs simply get different branch names.

## Out of scope

- **Branch name collision detection across labs** — if two labs produce the same branch in the same repo, git will error at worktree creation time. This is already handled by the existing error path. A future enhancement could detect this proactively.
- **Renaming branches on existing labs** — changing `branch_format` only affects new labs.
- **Push/remote tracking** — repolab doesn't manage remotes today and this spec doesn't change that.
