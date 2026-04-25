# SPEC

## §G GOAL

cli → ephemeral multi-repo labs for AI agents via git worktrees + go templates.

## §C CONSTRAINTS

- lang: Go. cli: cobra. tui: huh. config: viper.
- git: exec-based (no library).
- templates: `text/template` only. no custom engine.
- template src: embedded (go:embed) + user dir override.
- lab state: `<lab>/.repolab.yml` (YAML, one per lab).
- user config: `~/.config/repolab/config.toml` (TOML).
- labs base dir: configurable.
- per-lab tooling: `mise` + `mise tasks` in template. ?
- cross-repo analysis tools: `code-maat` inspired, out-of-box. ?

## §I INTERFACES

- cmd: `repolab --version` → print build version (set via `-ldflags`).
- cmd: `repolab init` → interactive first-run setup.
- cmd: `repolab lab create [name]` → new lab dir + worktrees. flags: `-r/--repos`, `-t/--template`, `--branch`, `--yes`, `--var key=val` (repeat).
- cmd: `repolab lab list` → list known labs.
- cmd: `repolab lab teardown <name>` → rm worktrees, branches, lab dir. flags: `-f/--force`. safety: blocks on dirty/unmerged worktrees unless `--force`.
- cmd: `repolab lab add-repo <lab>` → add repos to lab (huh multi-select from registered).
- cmd: `repolab lab remove-repo <lab>` → rm repos from lab. flags: `-f/--force`.
- cmd: `repolab lab repos <lab>` → print lab repo table.
- cmd: `repolab template list` → list available templates.
- cmd: `repolab template preview <name>` → show rendered `AGENTS.md`.
- cmd: `repolab template new <name>` → scaffold user tpl. flags: `--base <tpl>` (default `multi-repo`). opens `$EDITOR`.
- cmd: `repolab config show` → print config.
- cmd: `repolab config set <key> <value>` → keys: `labs_dir` | `templates_dir`. `~` expand.
- cmd: `repolab config repo add <path>` → register repo. warn-confirm if ∉ git.
- cmd: `repolab config repo list` → list registered repos.
- cmd: `repolab config repo remove` → interactive pick + unregister. warns if in active labs.
- file: `~/.config/repolab/config.toml` → `labs_dir`, `templates_dir`, `branch_format?`, `[[repos]]`.
- file: `<lab>/.repolab.yml` → state: `name`, `created_at`, `template`, `branch_format?`, `worktree_dir?`, `environments?[]`, `custom_vars?{}`, `repos[]{name,path,worktree_path,branch,environment?}`.
- file: `<tpl>/.repolab.tpl.yml` → meta: `name`, `description`, `worktree_dir`, `extends?`, `environments?[]{name,worktree_dir}`, `variables?[]{name,description,type?,options?,default?}`. ⊥ copied to lab.
- file: `<tpl>/**/*.sh` → rendered + 0o755 perm.
- file: `<tpl>/**/.gitkeep` → created empty (⊥ rendered).
- tpl vars: `LabName`, `Date`, `Repos[]{Name,Path,WorktreePath,Branch}`, `Environments[]{Name,Repos[]}` (multi-env), `Custom{<k>:<v>}`.
- tpl mode: `environments` → per-env `WorktreeDir`; vars use `.Environments`.
- tpl mode: `extends: <name>` → base render first, child overlays. chained extends ⊥ (error).
- tpl var prompt: `lab create` prompts `variables[]` (type `string`|`select`). `--var k=v` bypass. `--yes` uses `default`.
- tpl meta `post_init` → ⊥ (loader rejects w/ migration err).
- branch fmt: default `{{.LabName}}`. precedence: `--branch` > `config.branch_format` > default. multi-env appends `/<envName>`. result ! pass `ValidateBranchName`.
- lab name: ! match `^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`. ⊥ `..`. ⊥ `.lock` suffix.
- repo path register: normalized (`~` expand, abs, symlink eval). duplicates skipped.
- hooks: ⊥ (lifecycle exec removed; user runs scripts manually).

## §V INVARIANTS

- V1: ∀ lab → isolated env. ⊥ artifacts on source repo branches.
- V2: ∀ repo ∈ lab → git worktree @ template-defined path.
- V3: ∀ tpl file → rendered via `text/template` w/ tpl vars per §I.
- V4: `.repolab.tpl.yml` ∉ rendered output. meta only.
- V5: teardown ! rm worktrees & branches & lab dir. atomic best-effort.
- V6: tpl preview ! render `AGENTS.md` w/ sample vars.
- V8: branch name = `FormatBranch` output. default fmt `{{.LabName}}`. override: `--branch` flag > `config.branch_format` > default. multi-env appends `/<envName>`. result ! pass `ValidateBranchName` (git-legal).
- V9: cmd/ pkg ∉ business logic. delegate → internal/. (audited 2026-04-24)
- V10: tests cover `internal/...` only. cmd/ excluded (huh TUI ⊥ unit-testable).
- V11: critical pkgs (`internal/git`, `internal/lab`, `internal/template`, `internal/pathutil`, `internal/config`) ≥ 70% line cov. measured `go test ./internal/... -cover`.
- V12: ≥1 integration test → full lifecycle (config → repo register → lab create → lab list → lab teardown) on `t.TempDir()` w/ throwaway git repos. ⊥ network. ⊥ user $HOME.

## §T TASKS

id|status|task|cites
T1|x|scaffold cobra cli + root cmd|-
T2|x|impl `lab create` w/ worktrees|V1,V2,V8
T3|x|impl `lab list` reading `.repolab.yml`|I
T4|x|impl `lab teardown`|V5
T5|x|impl `template list`|I
T6|x|impl `template preview` rendering AGENTS.md|V6
T7|x|tpl render w/ `Vars{LabName,Date,Repos}`|V3
T8|x|viper config @ `~/.config/repolab/config.toml`|I
T9|x|embedded tpl via go:embed + user override|C
T10|x|A/B tpl w/ dual worktrees per repo|V2,V8
T12|x|goreleaser + release pipeline|-
T13|x|configurable branch fmt via `--branch` + config|V8
T14|x|cross-repo analysis tools (code-maat inspired)|C
T15|x|mise tasks bundled in default tpl|C
T16|x|raise `internal/git` cov ≥ 70% — exec wrappers, worktree add/rm, status parse, branch validate|V11
T17|x|raise `internal/pathutil` cov ≥ 70% — `~` expand, abs, symlink eval, dup detect|V11
T18|.|integration test `internal/lab/integration_test.go` — full lifecycle on tmp dirs w/ real git exec|V12

## §B BUGS

id|date|cause|fix
