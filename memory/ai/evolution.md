# repolab — Codebase Evolution

## Development Timeline

The project was built in a rapid 3-day sprint (Feb 27–Mar 1, 2026) — 24 commits total.

```mermaid
timeline
    title repolab Development Phases
    Feb 27 (15 commits) : Base project scaffold
                        : Hooks implementation
                        : Config management commands
                        : Teardown safety checks
                        : Add/Remove repo commands
                        : Template new command
                        : AGENTS.md preview before create
                        : post_init script support
                        : Unit tests (config + hooks)
    Feb 28 (8 commits)  : Template inheritance (extends)
                        : A/B environment template mode
                        : ab-test specs authored
                        : ab-test agent harness scripts
                        : A/B comparison scripts (compare-logs/tests/diff-envs)
                        : Agentic summary script (TypeScript + Deno)
                        : Rendering tests for ab-test scripts
                        : Spec consolidation + run-agents fix
    Mar 1 (1 commit)    : CHANGELOG added
```

## Change Hotspots

```mermaid
xychart-beta
    title "File Change Frequency (commits touching file)"
    x-axis ["template_test.go", "template.go", "lab.go", "advanced-templates spec", "state.go", "hooks.go", "config.go", "remove_repo.go"]
    y-axis "# commits" 0 --> 11
    bar [10, 6, 5, 7, 3, 4, 3, 3]
```

Most iterated files:
- **`internal/template/template_test.go`** (10 changes) — template engine was the primary growth axis
- **`internal/template/template.go`** (6 changes) — new capabilities added incrementally
- **`internal/lab/lab.go`** (5 changes) — lifecycle grew as features landed

## Key Design Decisions

### 1. Exec-based Git (no library)
**Decision:** Shell out to `git` binary rather than using a Go git library.
**Rationale:** Simpler, always up-to-date with latest git features, no dependency bloat.
**Location:** `internal/git/` — all funcs use `exec.Command("git", "-C", repoPath, ...)`

### 2. fs.FS-based Template System
**Decision:** Templates use `io/fs.FS` interface — embedded via `go:embed` but extensible to user dirs.
**Rationale:** Single rendering path works for both embedded and on-disk templates.
**Location:** `internal/template/embed.go` + `listEmbedded()` / `listUserDir()`

### 3. cmd/ Boundary
**Decision:** `cmd/` packages contain only CLI wiring (TUI, flags, output); no business logic.
**Rationale:** Keeps core logic testable without TUI interaction.
**Note:** `cmd/` packages are intentionally untested (huh forms not easily unit-testable).

### 4. State File in YAML
**Decision:** Lab state stored as `.repolab.yml` in each lab directory.
**Rationale:** Human-readable, discoverable by scanning directories (no central DB).
**Location:** `internal/lab/state.go`

### 5. Template Inheritance Added Late
**Decision:** `extends` field added in commit `99e7d3f` (not in original design).
**Rationale:** `ab-test` template needed `multi-repo` as a base without duplicating files.
**Constraint:** Single-level inheritance only — chained `extends` is a hard error.

### 6. A/B Environments as a Template Feature
**Decision:** Multi-environment mode is driven by `environments:` in `.repolab.tpl.yml`, not a separate CLI flag.
**Rationale:** Template encapsulates the environment structure; callers don't change.
**Impact:** `lab.Create()` detects the mode and switches between single/multi-env worktree creation.

### 7. Safety Checks Before Teardown
**Decision:** Default teardown checks for uncommitted work, unpushed branches, unmerged commits.
**Rationale:** Prevent data loss in AI-assisted workflows where agents may have made changes.
**Override:** `--force` flag available when user explicitly wants to discard work.

### 8. Hooks Are Optional Executables
**Decision:** Hooks are plain shell scripts looked up by path; no hook registry.
**Priority:** Lab-local (`<lab>/.repolab/hooks/<event>`) overrides global (`~/.config/repolab/hooks/<event>`).
**Non-blocking:** Hook failures print a warning but never abort the primary operation.
