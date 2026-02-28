# {{.LabName}} — A/B Lab

Created: {{.Date}}

## Purpose

This lab contains two isolated environments (A and B) for side-by-side comparison.
Each repo is checked out into both environments on separate branches, so you can
make independent changes and compare results without interference.

## Environments
{{range .Environments}}
### Environment {{.Name}}
{{range .Repos}}
- **{{.Name}}**
  - Worktree: `{{.WorktreePath}}`
  - Branch: `{{.Branch}}`
{{end}}{{end}}
## Workflow

1. Make changes in `env-a/repos/<repo>` for approach A
2. Make changes in `env-b/repos/<repo>` for approach B
3. Compare results across environments
4. Merge the winning approach back to your main branch

## Scratch Space

Use `scratch/` for notes, benchmarks, or outputs that span both environments.
