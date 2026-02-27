# Lab: {{.LabName}}

Created: {{.Date}}

## Overview

This is an isolated lab environment for multi-repo analysis and development.
Each repo below is checked out as a git worktree so you can work across them
without polluting the main branches.

## Repos

> **Note**: This list reflects the repos at lab creation time. Run `repolab lab repos {{.LabName}}` for the authoritative current state.
{{range .Repos}}
- **{{.Name}}**: `./{{.WorktreePath}}`
{{- end}}

## Structure

```
{{.LabName}}/
├── AGENTS.md       ← you are here
├── SPEC.md         ← lab goals and context (edit me)
├── analysis/       ← store generated docs and artifacts here
└── repos/          ← git worktrees for each repo
{{- range .Repos}}
    └── {{.Name}}/
{{- end}}
```

## Guidelines

- Work inside `repos/<name>/` for any code changes
- Keep generated artifacts in `analysis/`
- Each repo worktree is on its own branch (`{{range .Repos}}{{.Branch}}{{end}}`) — feel free to commit there
- Do not modify files outside this lab directory unless explicitly asked
