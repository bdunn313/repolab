# Advanced Template Features

## Status
**FULLY IMPLEMENTED** — 2026-02-27 (updated 2026-02-28)

### Completed
- **AGENTS.md preview during `lab create`** (Priority 1) — after template and repo selection,
  `cmd/lab/create.go` renders AGENTS.md with real vars (lab name, repo names, branches)
  using the new `itemplate.RenderFileToString` helper, displays it in a lipgloss border,
  then prompts `huh.Confirm` before proceeding; aborting exits cleanly without creating the lab.
- `internal/template/template.go` — added `RenderFileToString(t, fileName, vars)` which
  renders a single template file to a string (returns `""` if file absent, no error).
- `internal/template/template_test.go` — three new tests for `RenderFileToString`
  (var substitution, missing file returns empty, invalid syntax returns error).
- **`repolab template new <name>`** (Priority 3) — implemented 2026-02-27
  - `internal/template/template.go` — added `CopyTo(t, destDir)` (copies raw files
    including meta, no template rendering) and `Scaffold(base, destDir, name, desc)`
    (copies base + rewrites `.repolab.tpl.yml` with new name/description).
  - `cmd/template/new.go` — new Cobra command; prompts for `templates_dir` if unset
    (saves to config), copies the built-in `multi-repo` template, then opens
    `.repolab.tpl.yml` in `$EDITOR`/`$VISUAL` if set.
  - `cmd/template/template.go` — registered `newCmd`.
  - `internal/template/template_test.go` — four new tests: `TestCopyTo_CopiesAllFiles`,
    `TestCopyTo_FailsIfDestExists`, `TestScaffold_WritesNewMeta`, `TestScaffold_FailsIfDestExists`.
- **Post-template init script** (Priority 2) — implemented 2026-02-27
  - `internal/template/template.go` — added `PostInit string` field (yaml: `post_init,omitempty`)
    to `Meta`; `Render()` writes the post_init file verbatim (not through text/template) with
    0o755 permissions so shell syntax is preserved and the file is immediately executable.
  - `internal/lab/lab.go` — `Create()` calls `runPostInit()` after template rendering and
    state write; non-zero exit prints a warning to stderr but does not fail lab creation;
    script receives `REPOLAB_LAB_NAME` and `REPOLAB_LAB_DIR` environment variables and
    runs with `labDir` as its working directory.
  - `internal/template/template_test.go` — four new tests: `TestReadMeta_PostInit`,
    `TestReadMeta_PostInit_OmittedWhenEmpty`, `TestRender_PostInitFileIsExecutable`,
    `TestRender_PostInitFileNotRenderedAsTemplate`.
  - `internal/lab/postinit_test.go` — four new tests: `TestRunPostInit_NoScript`,
    `TestRunPostInit_RunsScript`, `TestRunPostInit_ReceivesEnvVars`,
    `TestRunPostInit_NonZeroExitReturnsError`.

- **Template Inheritance / Base Templates** — implemented 2026-02-27
  - `internal/template/template.go` — added `Extends string` field (yaml: `extends,omitempty`)
    to `Meta`; added `Base *Template` field to `Template` struct; extracted `renderFiles()`
    helper; `Render()` now renders the base template first (if `t.Base != nil`) then renders
    the child template on top, so child files overwrite base files.
  - `FindByName()` refactored: extracted `findInList()` helper; added `findBase()` which
    looks up the named base template and rejects chained inheritance (base that also extends).
    After finding a template, `FindByName()` resolves the `Extends` field and attaches the
    base as `t.Base`.
  - `internal/template/template_test.go` — six new tests: `TestReadMeta_Extends`,
    `TestReadMeta_Extends_OmittedWhenEmpty`, `TestRender_InheritanceRendersBaseFiles`,
    `TestRender_InheritanceChildOverridesBase`, `TestFindByName_ResolvesInheritance`,
    `TestFindByName_RejectsChainedInheritance`.

### Completed (all items)

---

### 1. A/B Environment Templates ✓ DONE

Implemented 2026-02-28.

**What was built:**
- `EnvSpec` struct (`name`, `worktree_dir`) added to `internal/template/template.go`
- `Environments []EnvSpec` field added to `Meta` (`yaml:"environments,omitempty"`)
- `EnvVar` struct (`Name string`, `Repos []RepoVar`) added; `Vars.Environments []EnvVar` added
- `internal/git/worktree.go` — added `EnvBranchName(labName, envName, repoName)` → `repolab/<lab>/<env>/<repo>`
- `internal/lab/state.go` — added `Environment string` (`yaml:"environment,omitempty"`) to `RepoState`
- `internal/lab/lab.go` `Create()` — branches on `len(opts.Template.Meta.Environments) > 0`:
  - Multi-env: iterates environments, creates one worktree per repo per env in each `env.WorktreeDir`; builds `envVars`; sets `vars.Environments`; `RepoState.Environment` tracks which env each worktree belongs to
  - Single-env: unchanged existing logic
- New embedded template `internal/template/templates/ab-test/` with `environments:` in `.repolab.tpl.yml`, an `AGENTS.md` that uses `{{range .Environments}}`, and `scratch/`, `env-a/repos/`, `env-b/repos/` dirs (held by `.gitkeep`)
- Tests: `TestEnvBranchName` (git), `TestReadMeta_Environments`, `TestReadMeta_Environments_OmittedWhenEmpty`, `TestRender_EnvironmentVarsRendered`, `TestList_ReturnsAbTestTemplate` (template), `TestWriteReadState_WithEnvironment`, `TestWriteReadState_SingleEnvHasNoEnvironmentField` (lab/state)

---

### 2. Template Inheritance / Base Templates ✓ DONE (2026-02-27)

Implemented 2026-02-27. User templates can declare `extends: <base-name>` in their
`.repolab.tpl.yml`. `FindByName()` resolves the base and `Render()` applies it first,
letting child files overwrite. Chained inheritance is rejected with an error.

---

### 3. Template-Level AGENTS.md Validation

Before creating a lab, show a rendered preview of what AGENTS.md will look like
(with real repo names substituted) and ask the user to confirm. This is currently
not done — the template is shown raw (with `{{.LabName}}` etc. visible).

**What needs to change:**
- In `cmd/lab/create.go`, after template + repo selection, render a preview using dummy vars
- Present with a `huh.Confirm` asking the user to proceed

---

### 4. Post-Template Init Script

Allow templates to declare a setup script that runs after the lab directory is created
(but before the user session begins):

```yaml
# .repolab.tpl.yml
name: multi-repo
post_init: "scripts/setup.sh"   # relative to template dir, copied and run in lab dir
```

This is different from a hook — it's template-defined, not user-defined, and runs once at
creation time. Good for installing mise dependencies, running `git submodule update`, etc.

---

### 5. User Template Directory UX

Currently the user can set `templates_dir` in config, but there's no CLI command to scaffold
a new user template. Consider:

```
repolab template new <name>
```

This would:
1. Ask for `templates_dir` if not configured
2. Copy the `multi-repo` embedded template as a starting point
3. Open the new template directory in the user's `$EDITOR`

**Key file:** `cmd/template/new.go` — new command

---

## Priority Order (all complete)
1. ✅ **AGENTS.md preview** during `lab create`
2. ✅ **Post-template init script**
3. ✅ **`repolab template new`**
4. ✅ **A/B environments**
5. ✅ **Template inheritance**

## Key Files
- `internal/template/template.go` — `Meta` struct, `Render()`, `FindByName()`
- `internal/lab/lab.go` — `Create()` for environment support
- `cmd/lab/create.go` — preview confirmation step
- `cmd/template/` — new `new.go` command
