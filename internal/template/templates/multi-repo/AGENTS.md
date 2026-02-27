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

## Running analysis

This lab includes a `mise.toml` with pre-configured analysis tasks. Run `mise tasks` to see
all available tasks.

**Cross-repo tasks** (run against all repos at once):

```bash
mise run all-git-logs     # export git logs for every repo → analysis/<name>-git.log
mise run all-complexity   # cloc across all repos → analysis/all-complexity.csv
```

**Per-repo tasks** (pass `REPO=<name>` to scope to one repo):

```bash
mise run git-log REPO=repo-a          # git log → analysis/repo-a-git.log
mise run complexity REPO=repo-a       # cloc → analysis/repo-a-complexity.csv
mise run maat-revisions REPO=repo-a   # code-maat hotspots → analysis/repo-a-revisions.csv
```

**Prerequisites:** `cloc` (`brew install cloc`), `leiningen` (`brew install leiningen`) for
code-maat tasks. See [Your Code as a Crime Scene](https://pragprog.com/titles/atcrime2/your-code-as-a-crime-scene-second-edition/) for analysis techniques.
