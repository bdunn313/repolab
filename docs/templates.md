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

*Required unless `environments` is set.

## Template variables

All template files have access to these variables via Go's `text/template` syntax:

### Always available

| Variable | Type | Description |
|---|---|---|
| `{{.LabName}}` | string | The lab name passed to `lab create` |
| `{{.Date}}` | string | ISO 8601 creation timestamp |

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
| `.Branch` | string | Git branch name (format: `repolab/<lab>/<repo>`) |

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

In multi-env mode, branches follow the pattern `repolab/<lab>/<env>/<repo>`.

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

Limitations:

- Chained inheritance is not supported (a base cannot also extend another template)
- Both the child and base must be discoverable (embedded or in `templates_dir`)

## Manual setup scripts

Templates do not support `post_init`. If your template includes setup scripts, they are
generated like any other file and are not run automatically.

Recommended workflow after `repolab lab create`:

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
