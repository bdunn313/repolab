# Project Documentation

## Status
**IMPLEMENTED** — 2026-02-27

### Completed
- `README.md` — full user-facing documentation with installation, quick start, commands table
  (updated to include config management, lab repo management, and teardown safety commands),
  templates section, configuration reference, and teardown safety section
- `CLAUDE.md` — architecture guide for AI assistants (already existed)
- Package-level doc comments in all `internal/` packages — config, git, lab, template, hooks

### Remaining / Future Work
- README may want a `## Hooks` section once hooks are used in practice

---

## Background
No user-facing documentation existed. This is a CLI tool with no README, no CLAUDE.md,
and no package-level doc comments. All three have different audiences and different value.

---

## 1. README.md

**Audience:** Anyone opening the repo — future-you, collaborators, GitHub visitors.
**Value:** Even for a personal tool, you'll forget the install path, flag names, and
setup steps between sessions.

### Recommended structure

```markdown
# repolab

Spin up isolated multi-repo lab environments for AI-assisted development.

## What it does
[2-3 sentence summary — what a lab is, why worktrees, who this is for]

## Installation
[go install command or build from source]

## Quick start
[3-5 commands: init → template list → lab create → lab list → lab teardown]

## Commands
[Brief table or description of each command group: init, lab, template]

## Templates
[Explain the multi-repo built-in template, how to add custom templates]

## Configuration
[Where config lives: ~/.config/repolab/config.toml, what fields mean]
```

### Key things to include
- `go install github.com/bdunn313/repolab@latest` or `go build` instructions
- The exact first-run flow: `repolab init` → `repolab lab create`
- Where labs are created (default: `~/Labs`)
- How to add custom templates (set `templates_dir` in config, create a folder with `.repolab.tpl.yml`)
- A link or mention of `SPEC.md` for design rationale

### Things to skip
- Comprehensive flag reference (cobra's `--help` handles this)
- Changelog (premature)
- Contributing guidelines (personal project)

---

## 2. CLAUDE.md

**Audience:** AI coding assistants working on the `repolab` codebase itself.
**Value:** This project is designed for AI-assisted work sessions — having a CLAUDE.md
for its own development is fitting and avoids repeated context-setting.

### Recommended content

**Architecture overview**
```
repolab/
├── cmd/            — Cobra CLI commands; thin orchestration only
│   ├── init.go     — interactive first-run setup
│   ├── lab/        — lab create/list/teardown commands
│   └── template/   — template list/preview commands
├── internal/
│   ├── config/     — viper-backed TOML config at ~/.config/repolab/config.toml
│   ├── git/        — exec-based git worktree operations (no git library)
│   ├── lab/        — core lifecycle: Create, List, Teardown + .repolab.yml state
│   ├── template/   — fs.FS-based template discovery and text/template rendering
│   └── hooks/      — lifecycle hook execution (currently stubbed)
└── internal/template/templates/
    └── multi-repo/ — the built-in template, embedded via go:embed
```

**Key conventions**
- Git worktrees use the branch naming scheme: `repolab/<lab-name>/<repo-name>`
- Lab state persists to `<lab-dir>/.repolab.yml` (see `internal/lab/state.go`)
- Templates are discovered from: (1) embedded FS, (2) user's `templates_dir` config value
- All template files pass through `text/template` with `Vars{LabName, Date, Repos[]}`
- `.repolab.tpl.yml` in a template dir is metadata only — not copied to the lab
- `cmd/` packages should not contain business logic; delegate to `internal/`

**Specs for planned work**
Point to `specs/` directory with a brief description of each file.

**What not to do**
- Don't add test coverage for `cmd/` files — huh TUI interaction is not easily testable
- Don't bypass the `internal/` boundary from `cmd/` with direct filesystem ops
- Don't embed git library; exec-based git is intentional (simpler, always up to date)

---

## 3. Package-level doc comments

**Audience:** `go doc` tool, IDEs, and developers reading package imports.
**Value:** Small effort, high signal. Currently packages have no `// Package ...` line.

### Add to each package file

**`internal/config/config.go`**
```go
// Package config manages repolab's persistent configuration stored at
// ~/.config/repolab/config.toml. It provides typed access to settings
// such as the labs directory, templates directory, and registered repos.
package config
```

**`internal/git/worktree.go`**
```go
// Package git wraps git CLI commands for worktree lifecycle management.
// All operations shell out to the system git binary via exec.Command.
package git
```

**`internal/lab/state.go`** (or lab.go — whichever is the primary file)
```go
// Package lab implements the core lab lifecycle: creating labs from templates,
// listing existing labs, and tearing them down including worktree cleanup.
// Lab metadata is persisted to .repolab.yml in each lab directory.
package lab
```

**`internal/template/template.go`**
```go
// Package template handles discovery and rendering of repolab lab templates.
// Templates are directories containing a .repolab.tpl.yml metadata file and
// any files to copy into the lab, rendered via Go's text/template engine.
// Built-in templates are embedded in the binary via go:embed.
package template
```

**`internal/hooks/hooks.go`** — already has a package doc comment, no change needed.

---

## Suggested order

1. **CLAUDE.md** — highest leverage for the current dev workflow (you + AI sessions)
2. **Package doc comments** — 10 minutes, helps `go doc` and IDEs immediately
3. **README.md** — write after a few more features stabilize so it doesn't go stale quickly

---

## Verification

```bash
# Check go doc output for each package
go doc ./internal/config
go doc ./internal/git
go doc ./internal/lab
go doc ./internal/template
```
