# repolab — Architecture Guide for AI Assistants

This file provides context for AI coding sessions working on the `repolab` codebase.

## What repolab does

`repolab` is a CLI tool that creates isolated multi-repo lab environments for AI-assisted
development. It uses git worktrees to check out multiple repos into a single named "lab"
directory, populates it with a template (AGENTS.md, scratch dirs, etc.), and tracks state
in a `.repolab.yml` file. Labs can be listed and torn down, which cleans up worktrees,
branches, and the lab directory.

## Package layout

```
repolab/
├── cmd/                    — Cobra CLI commands; thin orchestration only
│   ├── root.go             — root command, registers all subcommands
│   ├── init.go             — interactive first-run setup (huh forms)
│   ├── lab/                — lab create / list / teardown commands
│   └── template/           — template list / preview commands
├── internal/
│   ├── config/             — viper-backed TOML config at ~/.config/repolab/config.toml
│   ├── git/                — exec-based git worktree operations (no git library)
│   ├── lab/                — core lifecycle: Create, List, Teardown + .repolab.yml state
│   ├── template/           — fs.FS-based template discovery and text/template rendering
│   └── hooks/              — lifecycle hook execution (currently stubbed)
└── internal/template/templates/
    └── multi-repo/         — the built-in template, embedded via go:embed
```

## Key conventions

- **Branch naming**: `repolab/<lab-name>/<repo-name>` (see `git.BranchName`)
- **State file**: `<lab-dir>/.repolab.yml` — read/written by `internal/lab/state.go`
- **Template discovery**: embedded FS first, then user's `templates_dir` config value
- **Template rendering**: all template files pass through `text/template` with `Vars{LabName, Date, Repos[]}`
- **Meta file**: `.repolab.tpl.yml` in a template dir is metadata only — never copied to the lab
- **cmd/ boundary**: `cmd/` packages should not contain business logic; delegate to `internal/`
- **No git library**: exec-based git is intentional — simpler, always up to date with git features

## Template format

Each template is a directory with:
- `.repolab.tpl.yml` — metadata (`name`, `description`, `worktree_dir`)
- Other files rendered through `text/template` with `Vars{LabName, Date, Repos[]}`
- `.gitkeep` files create empty directories (not rendered through template engine)

## Config (`~/.config/repolab/config.toml`)

```toml
labs_dir = "~/Labs"
templates_dir = ""   # empty = embedded templates only

[[repos]]
path = "/path/to/repo"
```

## Lab state (`.repolab.yml`)

```yaml
name: lab-a
created_at: 2024-01-01T00:00:00Z
template: multi-repo
repos:
  - name: repo-a
    path: /abs/path/to/repo-a
    worktree_path: repos/repo-a   # relative to lab dir
    branch: repolab/lab-a/repo-a
```

## Testing approach

- `internal/lab/state_test.go` — YAML round-trip with `t.TempDir()`
- `internal/template/template_test.go` — `readMeta` and `Render` with `testing/fstest.MapFS`
- `internal/git/worktree_test.go` — pure string functions, no dependencies

**Do not** add tests for `cmd/` packages — `huh` TUI interaction is not easily unit-testable.

## Specs for planned work

Each file in `specs/` describes a focused implementation session:

| File | Topic |
|---|---|
| `specs/testing-unit.md` | Unit tests for state, template, git functions |
| `specs/project-documentation.md` | README, CLAUDE.md, package doc comments |
| `specs/hooks.md` | Lifecycle hook implementation |
| `specs/lab-repo-management.md` | add-repo / remove-repo commands |
| `specs/config-management.md` | Config editing commands |
| `specs/advanced-templates.md` | Custom template authoring features |
| `specs/analysis-tooling.md` | Analysis and reporting tooling |

## Build & run

```bash
go build -o repolab .
go test ./internal/...

./repolab init
./repolab template list
./repolab template preview multi-repo
./repolab lab create <name>
./repolab lab list
./repolab lab teardown <name>
```
