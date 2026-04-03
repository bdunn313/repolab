# Completed Specs

Summaries of completed implementation sessions.

---

## Safety Hardening: Paths + Transaction Recovery (`safety-hardening-paths-and-transactions.md`)

**Ask:** Harden path safety and make repo mutation flows recoverable after partial failures.

**Done:**
- Added `internal/pathutil.SafeJoin` + relative-path validation and wired it through create/add/remove/teardown path joins.
- Added template/state semantic validation (`validateTemplateMeta`, `validateState`) and state validation on read.
- Refactored `AddRepo` to track created worktrees and rollback on failure or state-write error.
- Refactored `RemoveRepo` to persist successful removals incrementally and return `ErrRemoveRepoIncomplete` on partial failure.
- Added coverage in `internal/lab/*_test.go` and `internal/template/*_test.go` for path rejection and transactional behavior.

---

## Template-Only Execution Model (`template-only-no-auto-exec.md`)

**Ask:** Remove automatic script execution (`hooks`, `post_init`) and require manual script runs.

**Done:**
- Removed lifecycle hook execution from lab lifecycle paths.
- Removed automatic create-time `post_init` execution from lab creation.
- Updated template loading to reject non-empty `post_init` with explicit migration guidance.
- Updated docs/tests to reflect manual script execution and no hook runtime behavior.

---

## Fix `add-repo` for Multi-Environment Labs (`fix-add-repo-multi-env.md`)

**Ask:** Make `lab add-repo` correctly handle A/B/multi-env labs.

**Done:**
- Added `Environments []string` to lab state and populated it at create time.
- Updated `AddRepo` to create one worktree per environment using env-aware branch naming.
- Added/updated tests for state round-trip and multi-env add-repo behavior.

---

## Simplify Built-In Templates (`simplify-templates.md`)

**Ask:** Reduce built-in template bloat and keep templates focused on structural context.

**Done:**
- Simplified AGENTS content to concise structural guidance.
- Removed bundled `mise.toml` files and heavyweight optional artifacts from base templates.
- Kept core shell-script tooling and ensured rendered `.sh` files receive executable permissions.
- Updated template tests to match simplified template outputs and executable behavior.

---

## Language-Agnostic Analysis Tooling (`static-analysis-improvements.md`)

**Ask:** Replace language-specific analysis scripts with language-agnostic multi-repo tooling.

**Done:**
- Replaced Go-specific analysis scripts with generic git/history/metrics scripts (`overview`, `cross-deps`, `hotspots`, `coupling`, `cross-refs`).
- Added cross-ecosystem dependency/reference extraction for common manifest formats.
- Kept outputs under `analysis/` with optional integrations (for example `cloc`) and sensible fallbacks.

---

## Template Overrides + Default Templates Dir (`template-overrides.md`)

**Ask:** Support practical user overrides of built-in templates and make template dir setup first-class.

**Done:**
- Set default `templates_dir` to the config location.
- Updated template listing/resolution so user templates override built-ins by name.
- Added templates directory setup to init flow.
- Updated list/render/lookup behavior and tests for override precedence.

---

## Unit Testing (`testing-unit.md`)

**Ask:** Add unit tests for the data persistence layer, template rendering engine, and pure git utility functions — highest-ROI targets with no external dependencies.

**Done:**
- `internal/lab/state_test.go` — YAML round-trip, file creation, missing file, empty repos
- `internal/template/template_test.go` — `readMeta` (valid/missing/invalid YAML), `Render` (var substitution, skips meta, subdirs, gitkeep, invalid syntax), `List` smoke test
- `internal/git/worktree_test.go` — `BranchName` and `RepoName` table-driven tests
- `internal/config/config.go` — extracted `loadFrom(cfgDir)` / `saveToDir(cfg, cfgDir)` helpers
- `internal/config/config_test.go` — six tests: defaults, round-trip, file creation, tilde expansion, invalid TOML, empty repos

---

## Project Documentation (`project-documentation.md`)

**Ask:** Create user-facing and developer documentation that didn't exist: README, CLAUDE.md architecture guide, and package-level doc comments.

**Done:**
- `README.md` — installation, quick start, commands table, templates section, configuration reference, teardown safety section
- `CLAUDE.md` — architecture guide for AI coding assistants (package layout, key conventions, specs index)
- Package-level `// Package ...` doc comments added to `internal/config`, `internal/git`, `internal/lab`, `internal/template`, `internal/hooks`

---

## Lifecycle Hooks (`hooks.md`)

**Ask:** Replace the no-op `hooks.Run()` stub with a real implementation that finds and executes user-defined shell scripts at lab lifecycle events.

**Done:**
- `internal/hooks/hooks.go` — `Run()` searches lab-local (`.repolab/hooks/<event>`) then global (`~/.config/repolab/hooks/<event>`) for executable scripts; runs the first found with `REPOLAB_LAB_NAME`, `REPOLAB_LAB_DIR`, `REPOLAB_EVENT` env vars; non-zero exit warns to stderr but does not fail the operation
- `internal/hooks/hooks_test.go` — 11 unit tests: `isExecutable`, `hookPaths`, and `Run` behavior (no hook, lab-local hook, env vars, non-zero exit, non-executable skip)

---

## Lab Repo Management (`lab-repo-management.md`)

**Ask:** Add commands to evolve a lab's repo set after creation — add new worktrees or remove existing ones without tearing down the whole lab.

**Done:**
- `internal/lab/lab.go` — `AddRepo(AddRepoOptions)` and `RemoveRepo(RemoveRepoOptions)` with worktree creation/deletion, state updates, and hook calls; `Create` now persists `WorktreeDir`
- `internal/lab/state.go` — added `WorktreeDir` field to `State` struct
- `internal/hooks/hooks.go` — added `EventPostAddRepo` and `EventPostRemoveRepo` constants
- `cmd/lab/add_repo.go` — `repolab lab add-repo <lab>`: filters already-included repos, huh multi-select of available registered repos
- `cmd/lab/remove_repo.go` — `repolab lab remove-repo <lab>`: huh multi-select with destructive-action confirmation
- `cmd/lab/repos.go` — `repolab lab repos <lab>`: prints current repo state as a lipgloss table
- AGENTS.md updated with staleness note pointing to `repolab lab repos` as authoritative source

---

## Config Management (`config-management.md`)

**Ask:** Add CLI commands for managing the registered repos list and scalar config settings without re-running the full interactive `init` flow.

**Done:**
- `internal/config/config.go` — `AddRepo(path)` and `RemoveRepo(path)` helpers (load + mutate + save)
- `cmd/config/config.go` — parent `config` subcommand
- `cmd/config/show.go` — `repolab config show`: prints labs_dir, templates_dir, numbered repo list
- `cmd/config/set.go` — `repolab config set <key> <value>`: supports `labs_dir` and `templates_dir` with `~` expansion
- `cmd/config/repo/repo.go` — parent `config repo` subcommand
- `cmd/config/repo/add.go` — validates path, warns if not a git repo, checks duplicates
- `cmd/config/repo/list.go` — numbered list of registered repos
- `cmd/config/repo/remove.go` — interactive huh.Select picker; warns if repo is in active labs
- `cmd/root.go` — registers `config.Cmd`

---

## Analysis Tooling (`analysis-tooling.md`)

**Ask:** Add pre-configured `mise` tasks to the `multi-repo` template for common cross-repository code analysis workflows (git log export, complexity counts, code-maat integration).

**Done:**
- `internal/template/templates/multi-repo/mise.toml` — `[env]` section with `LAB_NAME` via template var; per-repo tasks (`git-log`, `complexity`, `maat-revisions`); cross-repo tasks (`all-git-logs`, `all-complexity`) using `{{range .Repos}}` Go template
- `internal/template/templates/multi-repo/AGENTS.md` — added "Running analysis" section with usage examples and prerequisite notes (cloc, leiningen, code-maat)

---

## Teardown Safety Checks (`teardown-safety-checks.md`)

**Ask:** Before removing worktrees during `lab teardown` or `lab remove-repo`, detect and warn about uncommitted changes, unpublished branches, unmerged commits, and out-of-date branches. Add a `--force` flag to bypass.

**Done:**
- `internal/git/status.go` — `HasUncommittedChanges`, `HasUpstream`, `DefaultRemoteBranch`, `UnmergedCommits`, `OutOfDateCommits`, `WorktreeStatus` type, `CheckWorktree` aggregator
- `internal/git/status_test.go` — unit tests for pure parse helpers (`parsePorcelain`, `parseCommitLines`, `IsClean`)
- `internal/lab/lab.go` — `CheckTeardownSafety`, `ErrUnsafeWorktrees` sentinel error, `Force` field on `TeardownOptions` and `RemoveRepoOptions`, safety guards in `Teardown` and `RemoveRepo`
- `cmd/lab/teardown.go` — `--force`/`-f` flag; catches `*ErrUnsafeWorktrees`, renders per-repo warnings via `renderWorktreeWarnings`, re-prompts before continuing
- `cmd/lab/remove_repo.go` — same treatment; data-loss confirm replaces generic confirm when warnings exist

---

## Advanced Template Features (`advanced-templates.md`)

**Ask:** Five enhancements to the template system: AGENTS.md preview during `lab create`, post-template init scripts, `repolab template new`, A/B environment templates, and template inheritance.

**Done:**
- **AGENTS.md preview** — `cmd/lab/create.go` renders AGENTS.md with real vars after repo selection, displays in a lipgloss border, prompts `huh.Confirm` before proceeding; `internal/template/template.go` added `RenderFileToString(t, fileName, vars)` helper; 3 tests
- **Post-init script** — `Meta.PostInit` field (`post_init` in YAML); `Render()` writes it verbatim with 0o755; `internal/lab/lab.go` calls `runPostInit()` after state write with `REPOLAB_LAB_NAME`/`REPOLAB_LAB_DIR` env vars; non-zero exit warns but doesn't fail; 8 tests across template and lab packages
- **`repolab template new <name>`** — `CopyTo` and `Scaffold` helpers in template.go; `cmd/template/new.go` prompts for `templates_dir` if unset, copies `multi-repo` as base, opens `$EDITOR`; 4 tests
- **A/B environment templates** — `EnvSpec`/`EnvVar` structs; `Vars.Environments []EnvVar`; `EnvBranchName` in git package; `RepoState.Environment` field; `Create()` handles multi-env path; new embedded `ab-test` template; 7 tests across git, template, lab packages
- **Template inheritance** — `Meta.Extends` and `Template.Base` fields; `findBase()` rejects chained inheritance; `Render()` applies base first then child on top; 6 tests

---

## A/B Test — Agent Harness (`ab-test-agent-harness.md`)

**Ask:** Add `scripts/run-agents.sh` to the `ab-test` embedded template — a harness that runs the same prompt against env-a and env-b simultaneously in headless (background + log capture) or tmux (interactive windows) mode.

**Done (pure template addition):**
- `.repolab.tpl.yml` — added `post_init: scripts/setup.sh`
- `scripts/setup.sh` — makes all `scripts/*.sh` executable at lab creation
- `scripts/run-agents.sh` — flag parsing (`--agent`, `--repo`, `--tmux`, `--session`); validates agent on PATH; headless: parallel subshells → timestamped logs in `scratch/` + summary table; tmux: detached session with `env-a`/`env-b` windows, attaches or switches if already inside tmux; lab name and repo list embedded via `text/template` at creation time
- `mise.toml` — `run-claude`, `run-gemini`, `run-tmux` tasks
- 3 tests: `TestAbTestTemplate_PostInitIsSetupSh`, `TestAbTestTemplate_RunAgentsRendersLabName`, `TestAbTestTemplate_SetupShIsVerbatim`

---

## A/B Test — Comparison Tools (`ab-test-comparison-tools.md`)

**Ask:** Add diff and log comparison scripts to the `ab-test` template so users can compare what each agent produced without manual `cd` and git commands.

**Done (pure template addition):**
- `scripts/diff-envs.sh` — three-section unified diff (env-a changes, env-b changes, env-a vs env-b) relative to merge-base; `--repo` and `--output` flags; writes to `scratch/diff-<ts>-<repo>.diff`
- `scripts/compare-logs.sh` — side-by-side commit log since merge-base for both envs; `--repo` and `--count` flags; writes to `scratch/logs-<ts>-<repo>.txt`
- `scripts/compare-tests.sh` — runs arbitrary test command in both envs in parallel, diffs output; `--repo` flag; writes `scratch/tests-<ts>-<repo>-{a,b}.txt` and `.diff`
- `mise.toml` — `diff-envs`, `compare-logs`, `compare-tests`, `compare-all` tasks; `compare-all` uses `{{range}}` to embed all repo names at creation time
- 7 tests covering script existence, LAB_NAME/REPOS substitution, task presence, multi-repo rendering, and absence of raw `{{` syntax

---

## A/B Test — Agentic Summary (`ab-test-agentic-summary.md`)

**Ask:** Add `scripts/summarize.ts` to the `ab-test` template — a Bun/TypeScript script that gathers git context from both environments, calls the Claude API, and writes a structured markdown judgment to `scratch/`.

**Done (pure template addition):**
- `scripts/summarize.ts` — gathers commit log + diff since merge-base for each env via `execSync`; caps context at ~80k tokens with visible `[truncated]` marker; sends single-user-message prompt to Claude; writes front-matter + API response to `scratch/summary-<ts>.md`; supports `--repo`, `--model`, `--context`, `--output`, `--help` flags
- `package.json` — bun project manifest with `@anthropic-ai/sdk ^0.36.0`; `name` rendered via `{{.LabName}}`
- `mise.toml` — `[tools] bun = "latest"`, `ANTHROPIC_MODEL = "claude-sonnet-4-6"` in `[env]`, `[tasks.summarize]` running `bun run scripts/summarize.ts`
- 4 tests: script exists, template vars rendered (no raw `{{`), package.json has lab name + SDK dep, mise.toml has summarize task + bun tool + ANTHROPIC_MODEL

---

## Create Rollback (`fix-create-rollback.md`)

**Ask:** Fix `lab create` leaving orphaned git worktrees in source repos when creation fails partway through.

**Done:**
- `internal/lab/lab.go` — added `worktreeRecord` tracking slice and `cleanupAll` closure to `Create`; on any `AddWorktree` failure, `cleanupAll` removes all previously-created worktrees and branches before deleting the lab directory; applied to both single-env and multi-env loops; rollback errors printed to stderr
- `internal/lab/create_test.go` — `TestCreate_SingleEnv_WritesStateAndWorktrees` (happy path, verifies state file, branch naming, worktree entries) and `TestCreate_RollsBackWorktreesOnFailure` (one real repo + one non-git dir; asserts no dangling worktrees after error)

---

## Lab Name Validation (`lab-name-validation.md`)

**Ask:** Validate lab names against git branch rules before creation to give clear errors instead of opaque git failures.

**Done:**
- `internal/git/worktree.go` — added `ValidateLabName(name string) error`: checks non-empty, matches `^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`, rejects `..` and `.lock` suffix; table-driven tests in `internal/git/worktree_test.go`
- `cmd/lab/create.go` — calls `igit.ValidateLabName` in both the CLI-arg and TUI-input paths before any further processing

---

## Hooks Return Signature (`fix-hooks-return-signature.md`)

**Ask:** Change `hooks.Run` from returning an error it never produces to void, making the "hooks never fail the primary operation" contract explicit in the type system.

**Done:**
- `internal/hooks/hooks.go` — changed `Run` and `exec` to void; renamed `exec` → `execHook` to avoid shadowing the `os/exec` import alias
- `internal/lab/lab.go` — removed all `_ = hooks.Run(...)` assignments (8 call sites)
- `internal/hooks/hooks_test.go` — updated tests to call `Run(...)` directly without checking return value; renamed `TestRun_NonZeroExitReturnsNil` → `TestRun_NonZeroExitDoesNotPanic`

---

## Error Aggregation (`fix-error-aggregation.md`)

**Ask:** Replace `fmt.Errorf("%v", errs)` error aggregation in `Teardown` and `RemoveRepo` with `errors.Join` to preserve error types and produce readable output.

**Done:**
- `internal/lab/lab.go` — replaced both `fmt.Errorf("...: %v", errs)` calls with `fmt.Errorf("...: %w", errors.Join(errs...))`; added `"errors"` import

---

## Validate Git Repos on Register (`validate-git-repos-on-register.md`)

**Ask:** Check that paths registered via `repolab init` and `config repo add` are actual git repositories, with a warn-and-confirm prompt rather than a hard block.

**Done:**
- `internal/git/worktree.go` — added `IsRepo(path string) bool` using `git rev-parse --git-dir`; handles both regular repos and git worktrees; 3 tests in `worktree_test.go` (valid repo, plain dir, git worktree)
- `cmd/config/repo/add.go` — replaced `// TODO` with `IsRepo` check and `huh.Confirm` warn-and-confirm prompt
- `cmd/init.go` — added same `IsRepo` check in the path-validation branch

---

## Teardown State Preservation (`fix-teardown-state-on-error.md`)

**Ask:** Preserve `.repolab.yml` when `lab teardown` fails to remove a worktree, so the user can retry or investigate rather than losing state.

**Done:**
- `internal/lab/lab.go` — added `ErrTeardownIncomplete` error type; `Teardown` now gates `os.RemoveAll(labDir)` on `len(errs) == 0 || opts.Force`; returns `&ErrTeardownIncomplete{Errs: errs}` on failure, leaving state file intact; `Force: true` preserves best-effort removal
- `cmd/lab/teardown.go` — detects `*ErrTeardownIncomplete` and renders a targeted retry/force message; updated `--force` flag description
- `internal/lab/teardown_test.go` — `TestTeardown_PreservesStateOnWorktreeError` (makes `.git/worktrees` unwritable, asserts state file survives) and `TestTeardown_Force_RemovesLabDir` (asserts lab dir removed despite error when `Force: true`)

---

## Template Inheritance in Create (`fix-template-inheritance-in-create.md`)

**Ask:** Fix `lab create` and `template preview` silently dropping inherited files when a template uses `extends:`.

**Done:**
- `cmd/lab/create.go` — replaced manual name-match loop with `itemplate.FindByName` call so `Base` field is populated before rendering
- `internal/template/template.go` — `ReadAgentsMD` falls back to `t.Base` when child has no `AGENTS.md`; `RenderFileToString` applies same fallback
- 5 new tests in `template_test.go`: `TestReadAgentsMD_FallsBackToBase`, `TestReadAgentsMD_ChildOverridesBase`, `TestRenderFileToString_FallsBackToBase`, `TestRenderFileToString_NoBaseNoFile_ReturnsEmpty`, `TestRender_InheritedFiles`

---

## Template New `--base` Flag (`template-new-base-flag.md`)

**Ask:** Add `--base <name>` flag to `repolab template new` so users can scaffold from any template (e.g. `ab-test`), not just `multi-repo`.

**Done:**
- `cmd/template/new.go` — added `--base` string flag (default `"multi-repo"`) with `init()` registration; passes resolved template to `itemplate.FindByName`; updated `Short`/`Long` descriptions
- `internal/template/template.go` — `Scaffold` now starts from `base.Meta` and overrides only `Name` and `Description`; explicitly clears `Extends` and `PostInit` so scaffolded template is standalone
- 2 new tests: `TestScaffold_FromAbTest_PreservesEnvironments` and `TestScaffold_ClearsExtendsAndPostInit`

---

## Lab Core Unit Tests (`test-lab-core.md`)

**Ask:** Add unit tests for `internal/lab/lab.go` core functions (`Teardown`, `AddRepo`, `RemoveRepo`) which had zero direct coverage.

**Done:**
- `internal/lab/lab_test.go` — 6 tests: `TestTeardown_CleanLab_RemovesEverything`, `TestTeardown_DirtyWorktree_ReturnsErrUnsafe`, `TestTeardown_Force_RemovesDespiteDirty`, `TestAddRepo_SingleEnv_AppendsRepo`, `TestRemoveRepo_Clean_RemovesWorktreeAndBranch`, `TestRemoveRepo_Dirty_ReturnsErrUnsafe`
- Added `makeRepoWithRemote` helper (bare remote + `origin/main` pushed) required for safety-check tests that call `git log origin/main..branch`

---

## A/B Test Run-Agents Multi-Repo (`run-agents-multi-repo.md`)

**Ask:** Fix `scripts/run-agents.sh` in the `ab-test` template to iterate all repos when `--repo` is not given, instead of defaulting to the first repo only.

**Done:**
- `internal/template/templates/ab-test/scripts/run-agents.sh` — headless mode now iterates all repos in `REPOS` sequentially within each env's background subshell; `--repo` flag still targets a single repo; tmux mode unchanged (defaults to first repo with explanatory comment); removed early single-directory existence validation; per-repo directory check now inside loop with `warning:` + `continue` on missing dirs; `ENV_A_DIR`/`ENV_B_DIR` replaced by local vars inside `run_tmux()`

---

## Harden User Template Discovery (`harden-user-template-discovery.md`)

**Ask:** Make template enumeration resilient to single malformed user templates instead of aborting entirely.

**Done:**
- Added `Warning` type and `PrintWarnings` helper to `internal/template`
- Changed `listUserDir` to accumulate per-template errors as warnings instead of failing
- Updated `List` and `FindByName` signatures to return `([]*Template, []Warning, error)`
- All CLI callers (`template list`, `template preview`, `template new`, `lab create`) print warnings to stderr and continue with valid templates
- 3 tests: one valid + one malformed, all invalid, and embedded-still-works-with-broken-user-template

---

## Fix Repo Name Collision in Create (`fix-repo-name-collision-in-create.md`)

**Ask:** Detect and reject ambiguous repo names in `--repos` resolution instead of silently overwriting duplicates.

**Done:**
- Added `RepoDisplayName` and `ResolveRepoNames` to `internal/config/config.go`
- `ResolveRepoNames` builds a name→paths map and detects collisions before any lookup, returning an actionable error listing all colliding names and their full paths
- Simplified `cmd/lab/create.go:resolveRepos` to delegate to `config.ResolveRepoNames`
- 7 tests in `internal/config/resolve_test.go`: unique names, duplicate basename, duplicate detected even when not requested, unknown name, empty input, whitespace handling, and display name

---

## Fix Multi-Environment AGENTS Preview Parity (`fix-multi-env-agents-preview-parity.md`)

**Ask:** Make AGENTS preview render with the same data model used by `internal/lab.Create` for multi-env templates.

**Done:**
- Added `BuildVars` in `internal/lab/vars.go` as the single source of truth for building template variables, handling both single-env and multi-env modes
- Replaced inline preview var construction in `cmd/lab/create.go` with `ilab.BuildVars`, fixing the bug where multi-env templates always rendered with single-env semantics
- Updated `internal/lab/lab.go` Create to use `BuildVars`, removing duplicated variables and ensuring create and preview can never drift
- 3 tests in `internal/lab/vars_test.go`: single-env, multi-env, and parity test

---

## Normalize Init Repo Paths (`normalize-init-repo-paths.md`)

**Ask:** Ensure `repolab init` normalizes repo paths the same way `config repo add` does, eliminating relative/inconsistent entries.

**Done:**
- Added `pathutil.NormalizePath()` shared helper — expands `~`, resolves to absolute via `filepath.Abs`, canonicalizes symlinks via `filepath.EvalSymlinks` when path exists
- Both `cmd/init.go` and `cmd/config/repo/add.go` now use this function for consistent path storage
- Init gained duplicate detection: repos already in config (including those added in the same session) are skipped with a message
- Labs and templates directory paths entered during init are also normalized
- Tests cover empty input, relative→absolute, tilde expansion, symlink resolution, duplicate normalization, and non-existent paths

---

## Custom Template Variables (`custom-template-variables.md`)

**Ask:** Allow templates to declare custom variables in `.repolab.tpl.yml` that are prompted during `lab create` and available in template rendering.

**Done:**
- Added `VarSpec` type (`Name`, `Description`, `Type` string/select, `Options`, `Default`) and `Variables []VarSpec` to `Meta` with validation in `readMeta`
- Added `Custom map[string]string` to `Vars`, accessible in templates as `{{.Custom.KeyName}}`
- Added `--var key=value` repeatable flag and huh input/select wizard prompts in `cmd/lab/create.go`; `--yes` mode uses defaults
- Added `CustomVars map[string]string` to `State` for persistence in `.repolab.yml`
- Added `MergeVariables(base, child)` for inherited template variable merging
- 14 new tests covering meta parsing, all 6 validation cases, rendering, merge behavior, and state round-trip

---

## Configurable Branch Naming (`configurable-branch-naming.md`)

**Ask:** Replace hardcoded `repolab/<lab>/<repo>` branch naming with a configurable `branch_format` template, letting users align branches with team conventions (Jira tickets, descriptive prefixes, etc.).

**Done:**
- Replaced `BranchName` and `EnvBranchName` with `FormatBranch(format, labName, repoName, envName, customVars)` in `internal/git/worktree.go`; executes format as `text/template`, appends `/<envName>` for multi-env labs
- Added `BranchFormat` field to `Config` (`internal/config/config.go`) and `State` (`internal/lab/state.go`)
- Added `--branch` flag to `lab create` (`cmd/lab/create.go`); resolution order: `--branch` flag > `config.BranchFormat` > default (`{{.LabName}}`)
- Updated `Create` and `AddRepo` in `internal/lab/lab.go` and `BuildVars` in `internal/lab/vars.go` to use `FormatBranch`
- Updated tests in `worktree_test.go`, `vars_test.go`, and `create_test.go` for format-based branch naming
