# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.1] - 2026-07-10

### Fixed

- `create`, `add-repo`, and `config show` now read the merged repo list (explicit
  `[[repos]]` + watched-dir discoveries) instead of silently ignoring `repo_dirs`
  watched-directory repos — the same class of bug fixed for `config repo list` in
  0.2.0, which had only been fixed at that one call site

## [0.2.0] - 2026-07-09

### Added

- **Watched repo directories** (`repo_dirs`): register a directory via
  `config repo-dir add <path>` and repolab discovers its immediate git-repo children
  automatically on every config load, merged with explicitly registered repos (deduped
  by normalized path); `config repo-dir list` shows each watched dir with its live
  discovered-repo count; `config repo-dir remove` warns if discovered repos are in
  active labs; unreachable watched dirs are skipped with a stderr warning rather than
  failing config load

### Changed

- **Breaking**: main lifecycle commands are now top-level instead of nested under
  `lab` — `repolab create`, `repolab list`, `repolab teardown`, `repolab add-repo`,
  `repolab remove-repo`, `repolab repos` (previously `repolab lab <verb>`); `template`
  and `config` remain nested subcommands

### Fixed

- `config repo list` now returns the merged repo list (explicit `[[repos]]` + watched-dir
  discoveries) instead of silently ignoring watched-dir repos

## [0.1.0] - 2026-04-16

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
- **`ab-test` template**: built-in template that provisions two isolated environments
  (`env-a` / `env-b`) from the same set of repos, designed for running competing agents
  or approaches side-by-side and comparing results, with an agent harness
  (`scripts/run-agents.sh`, `--agent`/`--repo`/`--tmux`/`--session` flags, headless or
  tmux mode), `scripts/diff-envs.sh` (three-section unified diff vs merge-base),
  `scripts/compare-logs.sh` (side-by-side commit log), `scripts/compare-tests.sh` (runs
  a test command in both environments and diffs output), `scripts/summarize.ts`
  (Bun/TypeScript script that judges both environments via the Claude API), and
  matching `mise.toml` tasks (`run-claude`, `run-gemini`, `run-tmux`, `diff-envs`,
  `compare-logs`, `compare-tests`, `compare-all`, `summarize`)
- **Template inheritance**: templates can declare `extends` in `.repolab.tpl.yml` to
  inherit files from a base template and selectively override them; chained inheritance
  is rejected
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
  from a live lab without a full teardown; state file is updated accordingly; AGENTS.md
  carries a staleness note pointing to `repolab lab repos` as the authoritative source
- **`repolab lab repos <lab>`**: prints current repo state as a lipgloss table and surfaces
  staleness warnings when the state file may be out of date
- **Config management commands**: `config show`, `config set <key> <value>` (supports
  `labs_dir` and `templates_dir` with `~` expansion), `config repo add`, `config repo list`,
  `config repo remove` (interactive picker that warns if the repo is in active labs)
- **Teardown safety checks**: before removing any worktree `repolab` detects uncommitted
  changes, unpublished branches, unmerged commits, and out-of-date branches; per-repo
  warnings are rendered in the CLI; `--force` / `-f` bypasses all checks; applied to both
  `lab teardown` and `lab remove-repo`
- **Config file** (`~/.config/repolab/config.toml`): Viper-backed TOML with `labs_dir`,
  `templates_dir`, and a `[[repos]]` list; interactive `init` command writes first-run
  configuration
- **Unit tests**: YAML state round-trip, template rendering (var substitution, meta skip,
  `.gitkeep` passthrough, invalid syntax), `BranchName` / `RepoName` pure functions,
  and config load/save helpers
- **`README.md`**: installation, quick start, full commands table, template authoring guide,
  configuration reference, and teardown safety documentation
- **`CLAUDE.md`**: architecture guide for AI coding assistants covering package layout, key
  conventions, template format, and testing approach

### Fixed

- `run-agents.sh` in headless mode now iterates all repos sequentially when `--repo` is
  not specified, instead of silently processing only the first repo; directory validation
  moved inside the per-repo loop with a warning on missing dirs rather than an early exit

[Unreleased]: https://github.com/bdunn313/repolab/compare/v0.2.1...HEAD
[0.2.1]: https://github.com/bdunn313/repolab/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/bdunn313/repolab/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/bdunn313/repolab/releases/tag/v0.1.0
