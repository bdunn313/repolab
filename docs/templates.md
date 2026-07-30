# Template Authoring Reference

This document covers everything you need to create custom repolab templates.

## Quick start

```bash
# Scaffold from the default multi-repo template
repolab template new my-template

# Scaffold from ab-test for A/B comparison workflows
repolab template new --base ab-test my-template
```

The command copies the base template into your `templates_dir`, opens `.repolab.tpl.yml`
in `$EDITOR`, and you're ready to customize.

## Template structure

A template is a directory containing a metadata file and any number of files to render
into new labs:

```
my-template/
├── .repolab.tpl.yml    # required: template metadata (never copied to the lab)
├── AGENTS.md            # rendered into the lab root
├── mise.toml            # rendered into the lab root
├── scripts/
│   └── analyze.sh       # rendered into scripts/
└── scratch/
    └── .gitkeep         # creates an empty directory (not rendered)
```

Every file except `.repolab.tpl.yml` and `.gitkeep` files is processed through Go's
`text/template` engine before being written to the lab directory.

## Metadata file (`.repolab.tpl.yml`)

```yaml
name: my-template
description: What this template is for
worktree_dir: repos
extends: multi-repo
```

### Fields

| Field | Type | Required | Default | Description |
|---|---|---|---|---|
| `name` | string | yes | — | Template identifier, used with `lab create` and `template preview` |
| `description` | string | yes | — | Human-readable description shown in `template list` |
| `worktree_dir` | string | yes* | — | Directory for repo worktrees, relative to lab root |
| `extends` | string | no | — | Name of a base template to inherit from |
| `environments` | list | no | — | Multi-environment configuration (replaces `worktree_dir`) |
| `variables` | list | no | — | Custom variables collected at `repolab create` time (see [Custom variables](#custom-variables)) |

*Required unless `environments` is set.

## Template variables

All template files have access to these variables via Go's `text/template` syntax:

### Always available

| Variable | Type | Description |
|---|---|---|
| `{{.LabName}}` | string | The lab name passed to `lab create` |
| `{{.Date}}` | string | ISO 8601 creation timestamp |
| `{{.Custom}}` | map[string]string | Values for the variables this template declares, e.g. `{{.Custom.IssueKey}}` — nil when the template declares none |

### Single-environment mode

When the template uses `worktree_dir` (no `environments`):

| Variable | Type | Description |
|---|---|---|
| `{{.Repos}}` | []RepoVar | List of repos included in the lab |
| `{{.Environments}}` | — | nil in this mode |

Each repo in `{{.Repos}}` has:

| Field | Type | Description |
|---|---|---|
| `.Name` | string | Repository name (directory name of the original repo) |
| `.Path` | string | Absolute path to the original repository |
| `.WorktreePath` | string | Relative path to the worktree within the lab |
| `.Branch` | string | Git branch name (default: the lab name; see `branch_format`) |

### Multi-environment mode

When the template uses `environments`:

| Variable | Type | Description |
|---|---|---|
| `{{.Environments}}` | []EnvVar | List of environments |
| `{{.Repos}}` | — | nil in this mode |

Each environment in `{{.Environments}}` has:

| Field | Type | Description |
|---|---|---|
| `.Name` | string | Environment name (e.g., `a`, `b`) |
| `.Repos` | []RepoVar | Repos for this environment (same fields as above) |

In multi-env mode, the environment name is appended to the formatted branch name, so the
default branch is `<lab>/<env>`.

### Custom variables

A template can declare its own variables. repolab collects a value for each one at
`repolab create` time and exposes them to every rendered file as `{{.Custom.<Name>}}`.
`{{.Custom}}` is available in both single-environment and multi-environment mode.

Declare them under `variables` in `.repolab.tpl.yml`:

```yaml
name: feature-lab
description: Feature work driven by a tracker issue
worktree_dir: repos
variables:
  - name: IssueKey
    description: Issue key (e.g. ABC-123)
    default: NO-ISSUE
  - name: Env
    description: Target environment
    type: select
    options: [staging, prod]
    default: staging
```

Each entry supports:

| Field | Type | Required | Description |
|---|---|---|---|
| `name` | string | yes | Used as `{{.Custom.<name>}}`. Must be a valid Go identifier — a letter or `_` first, then letters, digits, or `_`. No dashes or dots |
| `description` | string | yes | Also used as the title of the interactive prompt |
| `type` | string | no | `string` (default) renders a text input; `select` renders a picker |
| `options` | list | for `select` | Choices offered by the interactive picker |
| `default` | string | no | Pre-fills the prompt, and is the value used under `--yes`. For `select`, must be one of `options` |

#### Value precedence

For each declared variable, in order:

1. `--var <Name>=<value>` on `repolab create` (repeatable)
2. otherwise, with `--yes`: the variable's `default` (empty string if it has none)
3. otherwise: an interactive prompt — a text input for `string`, a picker for `select`

#### Worked example

`~/.config/repolab/templates/feature-lab/.repolab.tpl.yml` — the metadata shown above.

`~/.config/repolab/templates/feature-lab/AGENTS.md`:

```
# Lab: {{.LabName}}

Working issue: **{{.Custom.IssueKey}}**
Target environment: `{{.Custom.Env}}`
{{range .Repos}}
### {{.Name}}
- Worktree: `{{.WorktreePath}}`
- Branch: `{{.Branch}}`
{{end}}
```

Create a lab, supplying both variables:

```bash
repolab create fix-login -t feature-lab -r repo-a --var IssueKey=ABC-123 --var Env=prod --yes
```

The rendered `AGENTS.md` in the lab:

```
# Lab: fix-login

Working issue: **ABC-123**
Target environment: `prod`

### repo-a
- Worktree: `repos/repo-a`
- Branch: `fix-login`
```

And the values are recorded in the lab's `.repolab.yml`:

```yaml
name: fix-login
created_at: 2026-01-05T09:12:44-05:00
template: feature-lab
custom_vars:
  Env: prod
  IssueKey: ABC-123
repos:
  - name: repo-a
    path: /Users/you/Code/repo-a
    worktree_path: repos/repo-a
    branch: fix-login
```

#### Persistence

Custom variable values live in the lab's `.repolab.yml` under `custom_vars`, and are
reused by `repolab add-repo` when it formats the branch name for a newly added repo.

There is no CLI command to change them after the lab is created — editing `custom_vars`
in `.repolab.yml` by hand is the only path, and it does not re-render already-generated
files.

#### Using custom variables in branch names

`branch_format` in `~/.config/repolab/config.toml` (or `--branch` on `repolab create`)
can reference custom variables:

```toml
branch_format = "{{.LabName}}/{{.Custom.IssueKey}}"
```

Creating lab `lab9` with `--var IssueKey=ABC-123` produces the branch `lab9/ABC-123`.
In multi-environment templates the environment name is appended after the formatted
name, e.g. `lab16/AB-9/control`.

This combination is a footgun. If the variable resolves to an empty string — or if the
selected template does not declare it at all — the formatted branch is invalid and lab
creation aborts before anything is created:

```
Error: formatting branch for repo-a: invalid branch name "lab10/": fatal: 'lab10/' is not a valid branch name
```

Give any variable referenced by `branch_format` a `default`, or always pass `--var` for it.

#### Preview

`repolab template preview <name>` renders custom variables using each variable's
`default`. Variables without a default preview as an empty string, so a preview is not
proof that the real render will be non-empty.

#### Inheritance

When a template uses `extends`, the base template's variables are collected first, then
the child's. A child variable with the same `name` overrides the base's declaration
entirely; base-only variables still apply, and they render in inherited files as well as
in the child's own files.

#### Non-interactive and CI use

Pass `--yes` even when every variable is supplied via `--var`. `repolab create` still
shows an AGENTS.md confirmation prompt, which blocks without a TTY.

`--var` details:

- Duplicate keys: the last flag wins
- Values may contain `=` — `--var K=a=b` sets `K` to `a=b`
- `--var K=` sets `K` to the empty string, overriding a declared `default`

#### Gotchas

- **Undeclared keys in templates never error.** `{{.Custom.Missing}}` renders the literal
  string `<no value>`. When a template declares no `variables` at all, `.Custom` is a nil
  map and every lookup behaves this way.
- **A `--var` key the template did not declare is silently dropped** — no error, no
  warning. It never reaches the template and is not written to `custom_vars`. Only
  declared variables are collected, so a variable must be declared by the template before
  it can be used at all. This is a current limitation, tracked by
  [issue #11](https://github.com/bdunn313/repolab/issues/11).
- **`--yes` with a variable that has no `default` silently yields an empty string.** There
  is no warning; the file renders with a blank where you expected a value.
- **`select` options are not enforced for `--var`.** `--var Env=BOGUS` is accepted,
  rendered, and persisted verbatim. `options` only constrain the interactive picker and
  the validation of `default`.
- **An invalid `variables` block silently removes the template from discovery.**
  See below.

#### Validation errors

A template whose `variables` block fails validation is dropped from template discovery.
`repolab template list` reports why, on stderr:

```
warning: skipping template "badname": variables[0].name "issue-key" is not a valid identifier
```

`repolab template preview badname` and `repolab create -t badname` do **not** print that
warning — they only report `template "badname" not found`. If a template you just wrote
has vanished, run `repolab template list` and read stderr.

The possible messages are:

| Message | Cause |
|---|---|
| `variables[0].name is required` | Missing or blank `name` |
| `variables[0].name "issue-key" is not a valid identifier` | `name` contains a dash, dot, or other non-identifier character |
| `variables[0].description is required` | Missing or blank `description` |
| `variables[0].type must be "string" or "select", got "bool"` | Unsupported `type` |
| `variables[0] (Foo): select type requires at least one option` | `type: select` with no `options` |
| `variables[0] (Foo): default "c" is not one of the options` | `default` is not present in `options` |
| `duplicate variable name "Foo"` | Two entries share a `name` |

### Example usage

Single-environment AGENTS.md:

```
# Lab: {{.LabName}}

## Repositories
{{range .Repos}}
### {{.Name}}
- Worktree: `{{.WorktreePath}}`
- Branch: `{{.Branch}}`
{{end}}
```

Multi-environment mise.toml task:

```toml
{{range .Environments}}
[tasks.test-env-{{.Name}}]
run = "cd {{(index .Repos 0).WorktreePath}} && go test ./..."
{{end}}
```

## Template inheritance

Set `extends` to inherit files from another template:

```yaml
name: my-custom
description: Custom analysis template
worktree_dir: repos
extends: multi-repo
```

How it works:

1. The base template's files are rendered first
2. The child template's files are rendered on top, overwriting any overlapping paths
3. If the child has no `AGENTS.md`, the base's `AGENTS.md` is used for preview
4. Custom variables are merged — base variables first, then child-only ones; a child
   variable with the same `name` replaces the base's declaration (see
   [Custom variables](#custom-variables))

Limitations:

- Chained inheritance is not supported (a base cannot also extend another template)
- Both the child and base must be discoverable (embedded or in `templates_dir`)

## Manual setup scripts

Templates do not support `post_init`. If your template includes setup scripts, they are
generated like any other file and are not run automatically.

Recommended workflow after `repolab create`:

1. Review generated scripts in the new lab directory
2. Run the scripts you want explicitly

## Multi-environment templates

Replace `worktree_dir` with `environments` to create A/B (or A/B/C/...) style labs:

```yaml
name: my-ab-template
description: Side-by-side comparison
environments:
  - name: a
    worktree_dir: env-a/repos
  - name: b
    worktree_dir: env-b/repos
```

Each environment gets its own set of worktrees on separate branches, enabling isolated
experiments against the same codebase.

## `.gitkeep` files

Files named `.gitkeep` create empty directories in the lab without being rendered through
the template engine. Use them for scratch directories and output folders:

```
scratch/
├── .gitkeep        # creates scratch/ as an empty dir
notes/
└── .gitkeep        # creates notes/ as an empty dir
```

## Built-in templates as examples

The embedded templates serve as complete examples:

- **multi-repo** (`internal/template/templates/multi-repo/`) — simple single-environment
  template with AGENTS.md and scratch directories
- **ab-test** (`internal/template/templates/ab-test/`) — full-featured multi-environment
  template with shell scripts, TypeScript summarization, and mise tasks

Run `repolab template preview <name>` to see what a template's AGENTS.md looks like with
your registered repos.
