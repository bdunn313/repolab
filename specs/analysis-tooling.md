# Analysis Tooling & Mise Integration

## Status
**IMPLEMENTED** — 2026-02-27

### Completed
- `internal/template/templates/multi-repo/mise.toml` — new file added to embedded template with:
  - `[env]` section exposing `LAB_NAME` via `{{.LabName}}` template variable
  - Per-repo tasks (`git-log`, `complexity`, `maat-revisions`) using `$REPO` env var pattern
  - Cross-repo tasks (`all-git-logs`, `all-complexity`); `all-git-logs` uses `{{range .Repos}}` Go template to generate a command per repo
- `internal/template/templates/multi-repo/AGENTS.md` — added "Running analysis" section with usage examples for all tasks and prerequisite notes
- Builds cleanly; all `./internal/...` tests pass

### Remaining / Future Work
- A dedicated `analysis` template (Option B from spec) — lower priority; `multi-repo` coverage is sufficient
- `mise task repolab:setup` for automated prerequisite installation via `brew` — optional quality-of-life

---

## Background
From the SPEC: *"Providing some sensible tools out of the box for cross-repository analysis of code
would be worthwhile... The `code-maat` project and `Your code as a Crime Scene` book have some
great tools and techniques."*

The user already has `code-maat` cloned locally at `/Users/brad/Code/code-maat`.

Tooling should use `mise` and `mise tasks` within the lab template — not baked into the CLI binary.
`mise` is already installed at `~/.local/bin/mise`.

## Goal
The `multi-repo` template (and potentially a new `analysis` template) should include a `mise.toml`
with pre-configured tasks for common code analysis workflows, ready to run out of the box in a lab.

## Proposed `mise.toml` Tasks

### Per-repo tasks (run against a single repo worktree)
```toml
[tasks.complexity]
description = "Run cloc on a repo to get line/complexity counts"
run = "cloc --by-file repos/$REPO --csv > analysis/$REPO-complexity.csv"

[tasks.git-log]
description = "Export git log in code-maat format for a single repo"
run = "git -C repos/$REPO log --all --numstat --date=short --format='---%n%ad,%an,%H' --no-renames -- . > analysis/$REPO-git.log"

[tasks.maat-revisions]
description = "Run code-maat revision analysis (requires lein + code-maat)"
run = "lein run -m code-maat.app -l analysis/$REPO-git.log -c git2 -a revisions > analysis/$REPO-revisions.csv"
```

### Cross-repo tasks
```toml
[tasks.all-git-logs]
description = "Export git logs for all repos"
run = "for d in repos/*/; do name=$(basename $d); git -C $d log --all --numstat --date=short --format='---%n%ad,%an,%H' --no-renames -- . > analysis/$name-git.log; done"

[tasks.summary]
description = "Print line counts across all repos"
run = "cloc repos/ --by-file --csv | tee analysis/all-complexity.csv"
```

## Template Changes

### Option A: Add `mise.toml` to the existing `multi-repo` template
Simplest. Every lab created with `multi-repo` gets the analysis tasks automatically.

### Option B: Add a new `analysis` template
A separate template that inherits the multi-repo layout but adds analysis tooling.
Might be cleaner but requires template inheritance or duplication.

**Recommendation: Option A** — add `mise.toml` to `multi-repo` now; templates can be split later.

## mise.toml Location
Place at the lab root (where the user will `cd` into). `mise` will pick it up automatically.

```
lab-a/
├── AGENTS.md
├── SPEC.md
├── mise.toml       ← new
├── analysis/
└── repos/
```

## Template Variables in mise.toml
`mise.toml` is not a Go template target currently — but it could be if we keep the file
extension as `.toml` and still pass it through `text/template`. Since TOML syntax doesn't
conflict with Go template delimiters (`{{` and `}}`), this should work fine.

Example with variables:
```toml
[env]
LAB_NAME = "{{.LabName}}"

[tasks.all-git-logs]
description = "Export git logs for all repos in {{.LabName}}"
run = """
{{range .Repos}}git -C {{.WorktreePath}} log --all --numstat --date=short \
  --format='---%n%ad,%an,%H' --no-renames > analysis/{{.Name}}-git.log
{{end}}
"""
```

## Prerequisites (document in AGENTS.md / README)
- `cloc` (`brew install cloc`)
- `leiningen` for code-maat (`brew install leiningen`)
- `code-maat` (Clojure project — need lein run or a pre-built uberjar)

## Key Files to Change
- `internal/template/templates/multi-repo/mise.toml` — new file (add to embedded template)
- `internal/template/templates/multi-repo/AGENTS.md` — add a "Running analysis" section
- Possibly a new `internal/template/templates/analysis/` directory for a dedicated template

## Notes
- `code-maat` requires a git log in a specific format; the `git-log` task above produces it
- The `analysis/` directory is already created by the template — tasks write output there
- Keep tasks generic (`$REPO` env var pattern) so they work for any lab regardless of repo count
- Consider a `mise task repolab:setup` that installs prereqs via `brew` for new users
