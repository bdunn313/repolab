# {{.LabName}} — A/B Lab

Created: {{.Date}}

## Environments
{{range .Environments}}
### {{.Name}}
{{range .Repos}}
- **{{.Name}}**: `{{.WorktreePath}}` (branch: `{{.Branch}}`)
{{end}}{{end}}

## Structure

- `env-a/repos/`, `env-b/repos/` — isolated worktrees per environment
- `scratch/` — shared notes, outputs, diffs
- `scripts/` — comparison and harness scripts (run `ls scripts/` to see available tools)

Do not modify files outside this lab directory unless explicitly asked.
