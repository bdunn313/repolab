# Lab: {{.LabName}}

Created: {{.Date}}

## Repos
{{range .Repos}}
- **{{.Name}}**: `./{{.WorktreePath}}`
{{- end}}

## Structure

- `repos/` — git worktrees (one per repo, each on its own branch)
- `analysis/` — generated artifacts
- `scripts/` — analysis scripts (run `ls scripts/` to see available tools)
- `SPEC.md` — lab goals (edit this)

Do not modify files outside this lab directory unless explicitly asked.
