# Completed Specs

Summaries of completed implementation sessions.

---

## Unit Testing (`testing-unit.md`)

**Ask:** Add unit tests for the data persistence layer, template rendering engine, and pure git utility functions — highest-ROI targets with no external dependencies.

**Done:**
- `internal/lab/state_test.go` — YAML round-trip, file creation, missing file, empty repos
- `internal/template/template_test.go` — `readMeta` (valid/missing/invalid YAML), `Render` (var substitution, skips meta, subdirs, gitkeep, invalid syntax), `List` smoke test
- `internal/git/worktree_test.go` — `BranchName` and `RepoName` table-driven tests
- `internal/config/config.go` — extracted `loadFrom(cfgDir)` / `saveToDir(cfg, cfgDir)` helpers
- `internal/config/config_test.go` — six tests: defaults, round-trip, file creation, tilde expansion, invalid TOML, empty repos

---

## Project Documentation (`project-documentation.md`)

**Ask:** Create user-facing and developer documentation that didn't exist: README, CLAUDE.md architecture guide, and package-level doc comments.

**Done:**
- `README.md` — installation, quick start, commands table, templates section, configuration reference, teardown safety section
- `CLAUDE.md` — architecture guide for AI coding assistants (package layout, key conventions, specs index)
- Package-level `// Package ...` doc comments added to `internal/config`, `internal/git`, `internal/lab`, `internal/template`, `internal/hooks`

---

## Lifecycle Hooks (`hooks.md`)

**Ask:** Replace the no-op `hooks.Run()` stub with a real implementation that finds and executes user-defined shell scripts at lab lifecycle events.

**Done:**
- `internal/hooks/hooks.go` — `Run()` searches lab-local (`.repolab/hooks/<event>`) then global (`~/.config/repolab/hooks/<event>`) for executable scripts; runs the first found with `REPOLAB_LAB_NAME`, `REPOLAB_LAB_DIR`, `REPOLAB_EVENT` env vars; non-zero exit warns to stderr but does not fail the operation
- `internal/hooks/hooks_test.go` — 11 unit tests: `isExecutable`, `hookPaths`, and `Run` behavior (no hook, lab-local hook, env vars, non-zero exit, non-executable skip)

---

## Lab Repo Management (`lab-repo-management.md`)

**Ask:** Add commands to evolve a lab's repo set after creation — add new worktrees or remove existing ones without tearing down the whole lab.

**Done:**
- `internal/lab/lab.go` — `AddRepo(AddRepoOptions)` and `RemoveRepo(RemoveRepoOptions)` with worktree creation/deletion, state updates, and hook calls; `Create` now persists `WorktreeDir`
- `internal/lab/state.go` — added `WorktreeDir` field to `State` struct
- `internal/hooks/hooks.go` — added `EventPostAddRepo` and `EventPostRemoveRepo` constants
- `cmd/lab/add_repo.go` — `repolab lab add-repo <lab>`: filters already-included repos, huh multi-select of available registered repos
- `cmd/lab/remove_repo.go` — `repolab lab remove-repo <lab>`: huh multi-select with destructive-action confirmation
- `cmd/lab/repos.go` — `repolab lab repos <lab>`: prints current repo state as a lipgloss table
- AGENTS.md updated with staleness note pointing to `repolab lab repos` as authoritative source

---

## Config Management (`config-management.md`)

**Ask:** Add CLI commands for managing the registered repos list and scalar config settings without re-running the full interactive `init` flow.

**Done:**
- `internal/config/config.go` — `AddRepo(path)` and `RemoveRepo(path)` helpers (load + mutate + save)
- `cmd/config/config.go` — parent `config` subcommand
- `cmd/config/show.go` — `repolab config show`: prints labs_dir, templates_dir, numbered repo list
- `cmd/config/set.go` — `repolab config set <key> <value>`: supports `labs_dir` and `templates_dir` with `~` expansion
- `cmd/config/repo/repo.go` — parent `config repo` subcommand
- `cmd/config/repo/add.go` — validates path, warns if not a git repo, checks duplicates
- `cmd/config/repo/list.go` — numbered list of registered repos
- `cmd/config/repo/remove.go` — interactive huh.Select picker; warns if repo is in active labs
- `cmd/root.go` — registers `config.Cmd`

---

## Analysis Tooling (`analysis-tooling.md`)

**Ask:** Add pre-configured `mise` tasks to the `multi-repo` template for common cross-repository code analysis workflows (git log export, complexity counts, code-maat integration).

**Done:**
- `internal/template/templates/multi-repo/mise.toml` — `[env]` section with `LAB_NAME` via template var; per-repo tasks (`git-log`, `complexity`, `maat-revisions`); cross-repo tasks (`all-git-logs`, `all-complexity`) using `{{range .Repos}}` Go template
- `internal/template/templates/multi-repo/AGENTS.md` — added "Running analysis" section with usage examples and prerequisite notes (cloc, leiningen, code-maat)

---

## Teardown Safety Checks (`teardown-safety-checks.md`)

**Ask:** Before removing worktrees during `lab teardown` or `lab remove-repo`, detect and warn about uncommitted changes, unpublished branches, unmerged commits, and out-of-date branches. Add a `--force` flag to bypass.

**Done:**
- `internal/git/status.go` — `HasUncommittedChanges`, `HasUpstream`, `DefaultRemoteBranch`, `UnmergedCommits`, `OutOfDateCommits`, `WorktreeStatus` type, `CheckWorktree` aggregator
- `internal/git/status_test.go` — unit tests for pure parse helpers (`parsePorcelain`, `parseCommitLines`, `IsClean`)
- `internal/lab/lab.go` — `CheckTeardownSafety`, `ErrUnsafeWorktrees` sentinel error, `Force` field on `TeardownOptions` and `RemoveRepoOptions`, safety guards in `Teardown` and `RemoveRepo`
- `cmd/lab/teardown.go` — `--force`/`-f` flag; catches `*ErrUnsafeWorktrees`, renders per-repo warnings via `renderWorktreeWarnings`, re-prompts before continuing
- `cmd/lab/remove_repo.go` — same treatment; data-loss confirm replaces generic confirm when warnings exist
