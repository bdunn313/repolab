# memory/ai — Agent Context Diagrams

Pre-built mermaid diagrams for fast codebase orientation. Read these before exploring source files.

| File | What it covers |
|---|---|
| [architecture.md](./architecture.md) | Package dependency graph, layering rules, create data flow |
| [template-system.md](./template-system.md) | Template discovery, rendering rules, variables, inheritance, built-in templates |
| [lab-lifecycle.md](./lab-lifecycle.md) | State model, branch naming, create/teardown/add-repo flows, hooks |
| [cli-commands.md](./cli-commands.md) | Full command tree, key flags, TUI libraries, config format |
| [evolution.md](./evolution.md) | Development timeline, hotspots, 8 key design decisions with rationale |

## Quick orientation

- **Entry point:** `main.go` → `cmd/root.go` → cobra subcommands
- **Core logic:** `internal/lab/lab.go` (Create, List, Teardown, AddRepo, RemoveRepo)
- **Template engine:** `internal/template/template.go` (Render, FindByName, List)
- **Git ops:** `internal/git/worktree.go` + `internal/git/status.go`
- **State:** `<lab-dir>/.repolab.yml` read/written by `internal/lab/state.go`
- **Config:** `~/.config/repolab/config.toml` managed by `internal/config/config.go`
- **Tests:** Only `internal/` is tested — `cmd/` is excluded (TUI not unit-testable)
