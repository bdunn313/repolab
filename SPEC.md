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
- repo-dir: config supports watched dirs (`repo_dirs`), distinct from `[[repos]]`. `Load()` rescans each live, merges discovered child repos into resolved repo list every call.
- repo-dir scan: immediate children only, non-recursive. git-only (no other VCS).
- repo-dir scan detection: ⊥ `internal/git.IsRepo`/`git rev-parse --git-dir` (upward-discovering, false-positive risk — §R1). ! stat literal `.git` entry per child via `os.ReadDir` + `os.Stat`, non-recursive. follow symlinked children via `entry.Info()`/`os.Stat` (§R2).
- repo-dir load failure: unreachable/missing watched dir → skip + stderr warn. `Load()` ! still succeed. ⊥ hard-error whole config over one stale `repo_dirs` entry.
- repo-dir merge: resolved repos = `[[repos]]` ∪ discovered(watched dirs), dedup by normalized abs path (reuse `internal/pathutil` normalization) before `ResolveRepoNames` collision check runs.
- cmd/ help snapshot: golden-file diff via stdlib `testing` only. ⊥ 3rd-party snapshot lib (keep lightweight, 0 added deps).

## §R RESEARCH

id|topic|finding|source
R1|repo-dir scan detection|`git rev-parse --git-dir` (used by `internal/git.IsRepo`, worktree.go:39) discovers upward thru ALL parent dirs, unbounded → false-positive if non-repo child sits under repo ancestor (eg dotfiles-managed $HOME). ⊥ reuse `IsRepo`/`git -C <child> rev-parse --git-dir` for bulk dir-seed scan. ∴ stat literal `.git` entry (file\|dir) per child directly, non-recursive. `GIT_CEILING_DIRECTORIES` = git's own bound but direct stat simpler, no subprocess.|git-scm.com/docs/git-rev-parse; git-scm.com/docs/git (GIT_CEILING_DIRECTORIES)
R2|go dir listing|`os.ReadDir` = immediate entries only, no recursion → fits "immediate children" scope (issue #2) exactly. Already local convention (`internal/lab/lab.go:178`, `internal/template/template.go:453`). Caveat: `DirEntry.IsDir()` Lstat-based → false for symlink→dir. ! call `entry.Info()`/`os.Stat` on resolved path to admit symlinked repo dirs.|pkg.go.dev/os (ReadDir, DirEntry); benhoyt.com/writings/go-readdir
R3|prior art|ghq (x-motemen/ghq) discovers repos under root dir via `filepath.WalkDir` + VCS-marker check (`.git`/`.hg`/`.svn`) per dir, `filepath.SkipDir` immediately on match → ⊥ descend into nested/vendored repos. symlinks resolved once then also skipped. repolab scope narrower (immediate children only, ⊥ recursive walk) so SkipDir trick moot, but "stat for marker, ⊥ shell to git" pattern backs R1.|github.com/x-motemen/ghq (local_repository.go: walkLocalRepositories, findVCSBackend)

? seed model unresolved: one-time `config repo add-dir <path>` (registers each discovered child as `RepoEntry` now, reuses existing add/dedup path §I `config repo add`) vs persistent `repo_dirs` config rescanned live in `Load()` (new schema, changes `Load()` behavior). user to decide — not chosen here.

## §I INTERFACES

- cmd: `repolab --version` → print build version (set via `-ldflags`).
- cmd: `repolab init` → interactive first-run setup. repo registration: prompt mode — individual repos | watched repo-dirs (`repo_dirs`) | both. loops chosen mode(s) til user done.
- cmd: `repolab create [name]` → new lab dir + worktrees. flags: `-r/--repos`, `-t/--template`, `--branch`, `--yes`, `--var key=val` (repeat).
- cmd: `repolab list` → list known labs.
- cmd: `repolab teardown <name>` → rm worktrees, branches, lab dir. flags: `-f/--force`. safety: blocks on dirty/unmerged worktrees unless `--force`.
- cmd: `repolab add-repo <lab>` → add repos to lab (huh multi-select from registered).
- cmd: `repolab remove-repo <lab>` → rm repos from lab. flags: `-f/--force`.
- cmd: `repolab repos <lab>` → print lab repo table.
- cmd: `repolab template list` → list available templates.
- cmd: `repolab template preview <name>` → show rendered `AGENTS.md`.
- cmd: `repolab template new <name>` → scaffold user tpl. flags: `--base <tpl>` (default `multi-repo`). opens `$EDITOR`.
- cmd: `repolab config show` → print config.
- cmd: `repolab config set <key> <value>` → keys: `labs_dir` | `templates_dir`. `~` expand.
- cmd: `repolab config repo add <path>` → register repo. warn-confirm if ∉ git.
- cmd: `repolab config repo list` → list repos, merged: explicit `[[repos]]` + watched-dir discovered.
- cmd: `repolab config repo remove` → interactive pick + unregister. warns if in active labs.
- cmd: `repolab config repo-dir add <path>` → register watched dir. warn-confirm if ∉ dir.
- cmd: `repolab config repo-dir list` → list watched dirs, each w/ live-discovered child repo count.
- cmd: `repolab config repo-dir remove` → interactive pick + unregister watched dir. warns if discovered repos in active labs.
- file: `~/.config/repolab/config.toml` → `labs_dir`, `templates_dir`, `branch_format?`, `[[repos]]`, `repo_dirs?[]`.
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
- V10: tests cover `internal/...` + cmd/ help-output snapshot (V18) only. cmd/ RunE logic ⊥ unit-tested (huh TUI ⊥ unit-testable).
- V11: critical pkgs (`internal/git`, `internal/lab`, `internal/template`, `internal/pathutil`, `internal/config`) ≥ 70% line cov. measured `go test ./internal/... -cover`.
- V12: ≥1 integration test → full lifecycle (config → repo register → lab create → lab list → lab teardown) on `t.TempDir()` w/ throwaway git repos. ⊥ network. ⊥ user $HOME.
- V13: ∀ T closing work in a V11 critical pkg → re-verify V11 (`go test ./internal/... -cover`) before marking `x`. ⊥ close on stale/assumed cov.
- V14: ∀ test-helper `git init` whose branch name is asserted downstream → pin via `git init -b <name>`. ⊥ rely on ambient `init.defaultBranch` (unset on CI runner → `master`; often set to `main` on dev machines, masking the bug locally).
- V15: ∀ cmd/ call site listing/selecting repos for actual use (`create`, `add-repo`, `config show`, `config repo list`) → output = `cfg.ResolvedRepos` (merged `[[repos]]` ∪ discovered). ⊥ raw `cfg.Repos`. exempt: registration-management call sites where explicit-only is the intended semantic (`init`, `config repo add`, `config repo remove`). grep-tested — `internal/config/reposelection_test.go` scans `cmd/**/*.go` for raw `cfg.Repos` outside the exempt list. (amended 2026-07-10, was scoped only to `config repo list`, B5)
- V16: `README.md` §Commands = current §I cmd list (cmd + subcommand + flags). ∀ cmd/subcommand add|change → README updated same change. drift checked via `/check`.
- V17: main-path cmds (`create`,`list`,`teardown`,`add-repo`,`remove-repo`,`repos`) ! top-level, ⊥ nested under `lab`. non-main-path cmds (`template`,`config`) ! stay subcommand-nested. (issue #5)
- V18: full cmd tree (root + ∀ subcommand, recursive) `--help` output ! match golden fixture. mismatch → test fail. expected on intentional CLI shape change (cmd/subcommand/flag/arg add|rm|rename) ∴ regen golden + review diff; unexpected fail ⟹ regression.
- V19: `README.md` §Configuration `config.toml` example ! omit any field in §I file schema (`labs_dir`,`templates_dir`,`branch_format?`,`[[repos]]`,`repo_dirs?[]`). ∀ config field add|rm → README §Configuration updated same change. drift checked via `/check` (manual, like V16 — no automated test per V10).
- V20: `init` repo registration ! offer mode choice — individual repos | repo-dirs | both. ⊥ individual-repos-only flow. (issue #7)
- V21: ∀ cmd/ site resolving tpl by name (`create`,`template preview`,`template new`) → `PrintWarnings(warnings)` ! run before return, incl. err path. ⊥ discard via `_`. invalid user tpl ∉ discovery ⟹ bare "not found" w/ no cause. (B6)
- V22: `--var` ! strict. undeclared key → err. malformed (⊥ `k=v`) → err ∀ tpl, incl. tpl w/ 0 declared vars. `select` var value ! ∈ `options`. ⊥ silent drop/accept. (B7,B9)
- V23: `--yes` + declared var w/o `default` → ⊥ silent empty. `collectCustomVars` docstring ! match actual behavior. policy ? — err vs documented-empty unresolved. (B8)
- V24: user-facing docs ! cover full tpl-authoring surface — ∀ tpl var ∈ §I.60, ∀ `.repolab.tpl.yml` field ∈ §I.57, ∀ `create` flag. README = overview + link; `docs/templates.md` = reference. broadens V16 (cmds only) + V19 (config.toml only). (B10)
- V25: README §Configuration `config.toml` example ! parse as valid TOML w/ intended semantics — ∀ top-level key before first `[[repos]]`. field presence ⊥ sufficient (V19 gap). (B11)
- V26: docs ⊥ assert literal branch pattern (`repolab/<lab>/<repo>`). ! reference `branch_format` + `DefaultBranchFormat` = `{{.LabName}}`. ∀ doc naming a Go symbol → symbol ! exist. (B12)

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
T18|x|integration test `internal/lab/integration_test.go` — full lifecycle on tmp dirs w/ real git exec|V12
T19|x|add tests for `internal/config` `Load`,`Save`,`Dir`,`AddRepo`,`RemoveRepo` → restore ≥70% cov|V11,V13
T20|x|add `repo_dirs` field to config schema + `Load()` scan/merge: stat `.git` per immediate child (⊥ `IsRepo`), follow symlinks, dedup by abs path, skip+warn unreachable dirs|C,R1,R2
T21|x|impl `config repo-dir add/list/remove` cmds|I
T22|x|tests: repo-dir scan (symlink child, missing dir, dedup vs `[[repos]]`, non-recursive boundary) — `internal/config` cov|V11,V13
T23|x|wire `config repo list` to `cfg.ResolvedRepos` (fix B3)|V15,I
T24|x|sync README §Commands w/ current cmd list (currently missing `config repo-dir add/list/remove`)|V16,I
T25|x|flatten `lab` subcmds → top-level: `create`,`list`,`teardown`,`add-repo`,`remove-repo`,`repos`. keep `template`,`config` nested. rm `cmd/lab` grouping, register cmds on root (issue #5)|V17,I
T26|x|add cmd/ help-output snapshot test: walk full cobra cmd tree recursive, golden-file diff, stdlib `testing` only, `-update`-style regen flag|V18,V10,C
T27|x|fix `create`/`add-repo`/`config show` to read `cfg.ResolvedRepos` (fix B5); broaden V15 to cover all repo-selection call sites; add `internal/config/reposelection_test.go` grep-scan guard|V15,B5
T28|x|init: add repo-registration mode prompt (individual \| repo-dirs \| both), loop chosen mode(s), reuse `config repo-dir add` validation path|V20,I,C
T29|.|surface tpl discovery warnings: `create.go:143` ⊥ `_`; `preview.go:31` + `new.go:82` PrintWarnings before err return|V21,B6
T30|.|strict `--var`: err on undeclared key, malformed pair (incl. 0-var tpl), select value ∉ `options`|V22,B7,B9
T31|.|resolve `--yes` no-default policy (?), impl + fix wrong `collectCustomVars` docstring|V23,B8
T32|x|document custom tpl vars (README + `docs/templates.md`); fix README TOML key ordering; fix stale branch-naming docs; add AGENTS.md docs-before-commit rule|V24,V25,V26,B10,B11,B12

## §B BUGS

id|date|cause|fix
B1|2026-07-09|`config.go` `Load`/`Save`/`Dir`/`AddRepo`/`RemoveRepo` shipped w/o tests; cov fell to 68.1% (< V11 70% floor)|T19 + V13
B2|2026-07-09|`internal/git` test helpers (`initRepo`/`initRepoWithRemote`, worktree_exec_test.go) ran bare `git init`; local branch name = ambient `init.defaultBranch` (unset on GH Actions runner → `master`) but 4 tests hardcode `"main"` → CI-only failures (issue #3), passed on dev machines w/ global `init.defaultBranch=main`|V14, fixed via `git init -b main`
B3|2026-07-09|`cmd/config/repo/list.go` reads `cfg.Repos` not `cfg.ResolvedRepos`; `repo_dirs` discovered repos computed in `Load()` (config.go:85) had no consumer despite §I.49 promising merged list|V15
B4|2026-07-10|README.md §Configuration `config.toml` example/narrative (T20 `repo_dirs` field, T21 `config repo-dir add`) never updated when those shipped; V16 only guarded the §Commands table, not the config-file schema example, so drift went undetected|T24 amend + V19
B5|2026-07-10|`cmd/create.go`, `cmd/add_repo.go`, `cmd/config/show.go` read `cfg.Repos` not `cfg.ResolvedRepos` — same root cause as B3, but T23's fix only rewired `config repo list`; V15 as written didn't cover sibling repo-selection call sites, so `create` never saw `repo_dirs`-discovered repos|V15 amend + T27
B6|2026-07-30|tpl discovery warnings dropped at 3 call sites: `cmd/template/preview.go:31` + `cmd/template/new.go:82` `return err` before `PrintWarnings(warnings)`; `cmd/create.go:143` discards via `_` on all paths (w/ `-t` the `List` branch @:112-116 never runs). `FindByName` returns warnings correctly on err (`template.go:227`) — only consumers drop them. ⟹ tpl w/ invalid `variables` silently ∉ discovery, user sees only `template "x" not found`|V21 + T29
B7|2026-07-30|`collectCustomVars` (`cmd/create.go:233`) builds result by iterating `varSpecs`, never `flagVals` ⟹ `--var Foo=bar` for undeclared `Foo` silently dropped. early return @:240 (0 declared vars) also shadows `parseVarFlags` ⟹ malformed `--var novalue` ⊥ validated|V22 + T30
B8|2026-07-30|`--yes` + declared var w/o `default` → `result[name] = spec.Default` (empty str, `create.go:256`), but docstring @:232 claims "variables without defaults produce an error". silent empty ⟹ confusing downstream abort when var ∈ `branch_format`: `invalid branch name "lab10/"`|V23 + T31
B9|2026-07-30|`select` `options` ⊥ enforced for `--var` — validated only in `huh.NewSelect` interactive path + meta `default` check (`validate.go:96`). `--var Env=BOGUS` accepted, rendered, persisted to `custom_vars`|V22 + T30
B10|2026-07-30|custom tpl vars (§I.57 `variables[]`, §I.60 `.Custom`, §I.63 prompt) shipped w/ 0 user-facing docs — absent from README var table, `.repolab.tpl.yml` field table, and all 3 `docs/templates.md` var tables. only trace = `--var` line in `create --help`. V16 guards §Commands table only, V19 config.toml only ⟹ tpl-authoring surface unguarded, feature undiscoverable|V24 + T32
B11|2026-07-30|README §Configuration example wrote `repo_dirs` after `[[repos]]` blocks; TOML assigns it to the last `[[repos]]` table ⟹ documented example silently ineffective (verified go-toml v2.2.4: top-level `repo_dirs`=nil, lands in `repos[1]`). V19 (B4 fix) required the field be *present*, ⊥ that the example be *valid*|V25 + T32
B12|2026-07-30|`docs/templates.md` asserted branches = `repolab/<lab>/<repo>` + `repolab/<lab>/<env>/<repo>`; AGENTS.md/CLAUDE.md repeated it and cited `git.BranchName`. stale since T13 shipped `branch_format` — actual `DefaultBranchFormat` = `{{.LabName}}` (`worktree.go:87`), `git.BranchName` no longer exists. docs never updated w/ T13|V26 + T32
