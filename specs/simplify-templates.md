# Simplify Templates

**Status:** Implemented

## Summary

Simplified both templates to thin, structural-facts-only AGENTS.md files (~17 lines each).
Removed `mise.toml` from both templates, `summarize.ts` and `package.json` from ab-test,
and `setup.sh` from both. The template engine now auto-sets executable permissions on `.sh`
files, eliminating the need for `post_init` setup scripts. All shell scripts are retained.
Tests updated: removed tests for deleted files, added `TestRender_ShellScriptsAreExecutable`
and `TestAbTestTemplate_ScriptsAreExecutable`.

## Motivation

The out-of-the-box templates have grown heavy. The AGENTS.md files are long and prescriptive, which recent research suggests has marginal-to-detrimental impact on agentic assistant performance. The templates also bundle tooling opinions (mise, code-maat, cloc, bun) that not every user wants. The goal is thin, extensible base templates that get out of the way.

## Problems with current templates

### multi-repo

1. **AGENTS.md is 82 lines** — mostly documenting mise tasks and static analysis scripts. Agents don't need a walkthrough of every task; they can read `mise tasks` or the script headers themselves.
2. **AGENTS.md prescribes workflow** ("Read them before exploring the code", "front-load the mechanical discovery work") — this is coaching that may hurt more than help.
3. **5 static analysis scripts + mise tasks** are bundled as core template content. Useful but heavyweight for a "base" template. Many labs won't need temporal coupling analysis.
4. **mise.toml has code-maat and cloc tasks** that require optional tooling with no auto-detection of whether they're relevant.
5. **SPEC.md** is fine — minimal, useful placeholder.

### ab-test

1. **AGENTS.md is 29 lines** — lighter, but still describes workflow steps the agent may or may not follow.
2. **7 scripts + package.json + mise.toml** — `summarize.ts` requires bun + Anthropic SDK, creating a non-trivial dependency chain for a template.
3. **mise.toml installs bun** via `[tools]` — opinionated toolchain choice baked into a "base" template.

## Changes

### 1. Minimal AGENTS.md for multi-repo

Replace the 82-line AGENTS.md with a short structural guide (~20 lines). Key principles:
- State the lab name, date, and repo list (the dynamic parts)
- Show the directory structure
- One-line mention of `scripts/` and `analysis/` — agents can discover contents themselves
- No workflow coaching, no "start here" instructions, no mise task documentation
- Keep the "do not modify files outside this lab" boundary rule (that's a genuine constraint, not coaching)

Proposed content:
```markdown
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
```

### 2. Minimal AGENTS.md for ab-test

Same philosophy — structural facts only:

```markdown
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
```

### 3. Remove mise.toml from both templates

Mise is an optional tool that not all users have. The scripts work standalone via `scripts/*.sh`. Users who want mise integration can add their own `mise.toml` — or we could provide it as a separate "mise addon" template in the future.

This removes:
- `multi-repo/mise.toml` (65 lines)
- `ab-test/mise.toml` (56 lines)

The scripts remain and are self-documenting (each has `--help` or a header comment).

### 4. Remove summarize.ts, package.json, and bun dependency from ab-test

The `summarize.ts` script requires bun + `@anthropic-ai/sdk` — a meaningful dependency footprint for a base template. Users who want AI-powered summaries can add this themselves; the diff and log scripts provide the raw material.

This removes:
- `ab-test/scripts/summarize.ts`
- `ab-test/package.json`
- The `[tools] bun = "latest"` requirement

### 5. Keep all shell scripts

The bash scripts are zero-dependency (require only standard unix tools + git) and self-documenting. They're the right level of "batteries included" for a base template:

**multi-repo:** `overview.sh`, `cross-deps.sh`, `hotspots.sh`, `coupling.sh`, `cross-refs.sh`
**ab-test:** `run-agents.sh`, `diff-envs.sh`, `compare-logs.sh`, `compare-tests.sh`

### 6. Update .repolab.tpl.yml

Remove `post_init: "scripts/setup.sh"` references if we can make the template engine set executable bits on `.sh` files by default. If not, keep `setup.sh` but it remains the only "infrastructure" script.

## What this achieves

| Metric | multi-repo before | multi-repo after | ab-test before | ab-test after |
|--------|-------------------|------------------|----------------|---------------|
| AGENTS.md lines | 82 | ~17 | 29 | ~18 |
| Total files | 10 | 8 | 12 | 8 |
| External deps | mise, cloc (opt), lein (opt) | none (cloc opt) | mise, bun, anthropic-sdk | none |
| Template opinions | high | low | high | low |

## Out of scope

- Template inheritance/composition system (future feature — would let users layer mise, summarize, etc. on top)
- Removing or changing SPEC.md (already minimal and useful)
- Changes to template rendering engine or state file format
