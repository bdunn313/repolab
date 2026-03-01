# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-02-28

### Added

- **`ab-test` template**: new built-in template that provisions two isolated environments
  (`env-a` / `env-b`) from the same set of repos, designed for running competing agents
  or approaches side-by-side and comparing results
- **Template inheritance**: templates can declare `extends` in `.repolab.tpl.yml` to
  inherit files from a base template and selectively override them; chained inheritance
  is rejected
- **`scripts/run-agents.sh`** (ab-test): agent harness that runs the same prompt against
  both environments simultaneously — headless mode captures timestamped logs in `scratch/`,
  tmux mode opens interactive windows; supports `--agent`, `--repo`, `--tmux`, `--session`
  flags; lab name and repo list are embedded at creation time via `text/template`
- **`scripts/diff-envs.sh`** (ab-test): three-section unified diff — env-a changes,
  env-b changes, and env-a vs env-b — relative to merge-base; `--repo` and `--output` flags
- **`scripts/compare-logs.sh`** (ab-test): side-by-side commit log for both environments
  since merge-base; `--repo` and `--count` flags
- **`scripts/compare-tests.sh`** (ab-test): runs an arbitrary test command in both
  environments in parallel and diffs the output; `--repo` flag
- **`scripts/summarize.ts`** (ab-test): Bun/TypeScript script that gathers commit log and
  diff context from both environments, caps at ~80k tokens, calls the Claude API, and writes
  a structured markdown judgment to `scratch/summary-<ts>.md`; supports `--repo`, `--model`,
  `--context`, `--output` flags
- **`scripts/setup.sh`** (ab-test): post-init hook that makes all `scripts/*.sh` executable
  at lab creation
- **`mise.toml` tasks** (ab-test): `run-claude`, `run-gemini`, `run-tmux`, `diff-envs`,
  `compare-logs`, `compare-tests`, `compare-all` (iterates all repos), `summarize`;
  `bun = "latest"` tool declared; `ANTHROPIC_MODEL` env var set to `claude-sonnet-4-6`

### Fixed

- `run-agents.sh` in headless mode now iterates all repos sequentially when `--repo` is
  not specified, instead of silently processing only the first repo; directory validation
  moved inside the per-repo loop with a warning on missing dirs rather than an early exit

## [0.1.0] - 2026-02-27

### Added

- **Core CLI** (`repolab`): `lab create`, `lab list`, `lab teardown`, `template list`,
  `template preview`, and interactive `init` commands built with Cobra and huh TUI forms
- **Lab lifecycle**: checks out multiple repos into git worktrees under a named lab
  directory, tracks state in `.repolab.yml`, and tears down worktrees and branches cleanly
- **Branch naming convention**: `repolab/<lab-name>/<repo-name>` applied consistently
  across create, add-repo, and teardown
- **`multi-repo` template**: default embedded template with `AGENTS.md`, `SPEC.md`,
  analysis scratch directory, and `mise.toml` pre-configured with per-repo tasks
  (`git-log`, `complexity`, `maat-revisions`) and cross-repo tasks (`all-git-logs`,
  `all-complexity`) using Go template iteration
- **Template system**: `fs.FS`-based discovery supporting both embedded templates and a
  user-defined `templates_dir`; `text/template` rendering with `Vars{LabName, Date, Repos}`;
  `.gitkeep` files create empty directories without being rendered; `.repolab.tpl.yml`
  metadata is never copied into the lab
- **`post_init` scripts**: templates declare a `post_init` shell script that runs after lab
  creation with `REPOLAB_LAB_NAME` and `REPOLAB_LAB_DIR` env vars; non-zero exit warns to
  stderr but does not fail the operation
- **`repolab template new <name>`**: scaffolds a new user template by copying `multi-repo`
  as a base, prompts to set `templates_dir` if unset, and opens the result in `$EDITOR`
- **AGENTS.md preview**: `lab create` renders AGENTS.md with real vars after repo selection
  and shows it in a lipgloss border before prompting for final confirmation
- **`lab add-repo` / `lab remove-repo`**: add new worktrees to or remove existing worktrees
  from a live lab without a full teardown; state file and hooks are updated accordingly;
  AGENTS.md carries a staleness note pointing to `repolab lab repos` as the authoritative source
- **`repolab lab repos <lab>`**: prints current repo state as a lipgloss table and surfaces
  staleness warnings when the state file may be out of date
- **Config management commands**: `config show`, `config set <key> <value>` (supports
  `labs_dir` and `templates_dir` with `~` expansion), `config repo add`, `config repo list`,
  `config repo remove` (interactive picker that warns if the repo is in active labs)
- **Teardown safety checks**: before removing any worktree `repolab` detects uncommitted
  changes, unpublished branches, unmerged commits, and out-of-date branches; per-repo
  warnings are rendered in the CLI; `--force` / `-f` bypasses all checks; applied to both
  `lab teardown` and `lab remove-repo`
- **Lifecycle hooks**: `hooks.Run()` searches lab-local (`.repolab/hooks/<event>`) then
  global (`~/.config/repolab/hooks/<event>`) for executable scripts and runs the first
  found; hook events: `post_create`, `post_add_repo`, `post_remove_repo`, `post_teardown`;
  env vars: `REPOLAB_LAB_NAME`, `REPOLAB_LAB_DIR`, `REPOLAB_EVENT`
- **Config file** (`~/.config/repolab/config.toml`): Viper-backed TOML with `labs_dir`,
  `templates_dir`, and a `[[repos]]` list; interactive `init` command writes first-run
  configuration
- **Unit tests**: YAML state round-trip, template rendering (var substitution, meta skip,
  `.gitkeep` passthrough, invalid syntax), `BranchName` / `RepoName` pure functions,
  config load/save helpers, and hooks behavior (11 tests covering `isExecutable`,
  `hookPaths`, env vars, non-zero exit, non-executable skip)
- **`README.md`**: installation, quick start, full commands table, template authoring guide,
  configuration reference, and teardown safety documentation
- **`CLAUDE.md`**: architecture guide for AI coding assistants covering package layout, key
  conventions, template format, and testing approach

[Unreleased]: https://github.com/bdunn313/repolab/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/bdunn313/repolab/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/bdunn313/repolab/releases/tag/v0.1.0
