# repolab

Spin up isolated multi-repo lab environments for AI-assisted development.

## What it does

`repolab` creates named "lab" directories that check out multiple git repos as worktrees
side-by-side. Each lab is populated with a template — an AGENTS.md describing the repos,
scratch directories, and any other files your AI assistant needs to orient itself. Labs can
be listed and torn down cleanly, removing worktrees and branches without touching your main
branches.

## Installation

```bash
go install github.com/bdunn313/repolab@latest
```

Or build from source:

```bash
git clone https://github.com/bdunn313/repolab
cd repolab
go build -o repolab .
```

## Quick start

```bash
# 1. Run first-time setup (sets labs dir, registers your repos)
repolab init

# 2. See available templates
repolab template list

# 3. Preview a template's AGENTS.md
repolab template preview multi-repo

# 4. Create a lab
repolab lab create my-feature

# 5. See all labs
repolab lab list

# 6. Tear down when done (removes worktrees, branches, and lab dir)
repolab lab teardown my-feature
```

## Commands

### Setup

| Command | Description |
|---|---|
| `repolab init` | Interactive first-run setup |

### Lab management

| Command | Description |
|---|---|
| `repolab lab create <name>` | Create a new lab from a template |
| `repolab lab list` | List all existing labs |
| `repolab lab teardown <name>` | Remove a lab and its worktrees |
| `repolab lab teardown --force <name>` | Teardown without safety checks |
| `repolab lab repos <name>` | List repos in a lab |
| `repolab lab add-repo <name>` | Add a repo to an existing lab |
| `repolab lab remove-repo <name>` | Remove a repo from an existing lab |

### Template management

| Command | Description |
|---|---|
| `repolab template list` | List available templates |
| `repolab template preview <name>` | Preview a template's AGENTS.md |
| `repolab template new <name>` | Scaffold a new custom template |
| `repolab template new --base ab-test <name>` | Scaffold from a specific base template |

### Config management

| Command | Description |
|---|---|
| `repolab config show` | Print current config |
| `repolab config set <key> <value>` | Set a config value (`labs_dir`, `templates_dir`) |
| `repolab config repo list` | List registered repos |
| `repolab config repo add <path>` | Register a repo |
| `repolab config repo remove` | Interactively remove a registered repo |

## Templates

Templates are directories containing a `.repolab.tpl.yml` metadata file and any other files
to be rendered into the lab. Files are processed through Go's `text/template` engine with
these variables:

| Variable | Description |
|---|---|
| `{{.LabName}}` | The lab name |
| `{{.Date}}` | ISO 8601 creation date |
| `{{.Repos}}` | Slice of repos (single-env mode), each with `.Name`, `.Path`, `.WorktreePath`, `.Branch` |
| `{{.Environments}}` | Slice of environments (A/B mode), each with `.Name` and `.Repos` |

### Built-in templates

**multi-repo** (default) — creates an AGENTS.md describing all repos and their worktree
locations, plus scratch directories for notes and analysis. Good for feature work, code
review, and cross-repo refactoring.

**ab-test** — creates two isolated environments (`env-a` and `env-b`) with separate
worktrees per repo, designed for running competing AI agents against the same codebase.
Includes:

- `scripts/run-agents.sh` — runs the same prompt against both environments in parallel
  (headless with log capture, or interactive via tmux)
- `scripts/diff-envs.sh` — unified diff of changes in each environment
- `scripts/compare-logs.sh` — side-by-side commit history comparison
- `scripts/compare-tests.sh` — runs a test command in both environments and diffs output
- `scripts/summarize.ts` — calls the Claude API to produce a structured markdown judgment
  comparing both environments (requires [Bun](https://bun.sh) and `ANTHROPIC_API_KEY`)
- `mise.toml` — pre-configured tasks for all of the above

### Creating custom templates

The fastest way to create a custom template:

```bash
# Scaffold from the default multi-repo template
repolab template new my-template

# Or scaffold from ab-test
repolab template new --base ab-test my-template
```

This copies the base template into your `templates_dir`, opens `.repolab.tpl.yml` in
`$EDITOR`, and you're ready to customize. If `templates_dir` isn't set, the command
prompts you to configure it.

To create a template manually:

1. Create a directory (e.g., `~/.config/repolab/templates/my-template/`)
2. Add a `.repolab.tpl.yml` metadata file (see below)
3. Add any files you want rendered into new labs
4. Set `templates_dir` in your config to point to the parent directory

### Template metadata (`.repolab.tpl.yml`)

```yaml
name: my-template
description: What this template is for
worktree_dir: repos              # where repo worktrees are placed (relative to lab dir)
post_init: scripts/setup.sh      # optional: runs once after lab creation
extends: multi-repo              # optional: inherit files from another template
```

All fields:

| Field | Required | Description |
|---|---|---|
| `name` | yes | Template identifier |
| `description` | yes | Human-readable description |
| `worktree_dir` | yes* | Directory for repo worktrees, relative to lab dir |
| `post_init` | no | Script to run after lab creation (copied verbatim, not rendered) |
| `extends` | no | Name of a base template to inherit files from (no chaining) |
| `environments` | no | List of environments for A/B-style templates (replaces `worktree_dir`) |

*Required unless `environments` is set.

**Template inheritance:** When `extends` is set, files from the base template are rendered
first, then files from the child template overlay on top. This lets you customize just an
AGENTS.md or add scripts without duplicating the entire base. Chained inheritance (a base
that also extends another) is not supported.

**Post-init scripts:** The `post_init` script runs in the lab directory with
`REPOLAB_LAB_NAME` and `REPOLAB_LAB_DIR` environment variables set. A non-zero exit
prints a warning but does not fail lab creation.

**Multi-environment templates:** Replace `worktree_dir` with `environments` to create
multiple isolated worktree sets:

```yaml
environments:
  - name: a
    worktree_dir: env-a/repos
  - name: b
    worktree_dir: env-b/repos
```

In environment mode, use `{{.Environments}}` instead of `{{.Repos}}` in your template
files. Each environment has `.Name` (string) and `.Repos` (same fields as single-env repos).

See [docs/templates.md](docs/templates.md) for the full template authoring reference.

## Teardown safety

`repolab lab teardown` and `repolab lab remove-repo` check each worktree for potential data
loss before removing it:

- Uncommitted changes
- Branch never pushed to a remote
- Commits not yet merged into the default branch
- Commits on the remote not yet pulled locally

When any of these conditions are detected, the command displays a per-repo warning and prompts
for confirmation before proceeding. Pass `--force` / `-f` to skip all checks.

If a worktree removal fails, the lab's state file (`.repolab.yml`) is preserved so you can
investigate and retry.

## Lifecycle hooks

repolab runs hook scripts at key points in the lab lifecycle. Hooks are optional — if no
script is found, nothing happens.

### Events

| Event | When it fires |
|---|---|
| `post-create` | After a lab is created |
| `pre-teardown` | Before worktrees are removed during teardown |
| `post-teardown` | After a lab is fully torn down |
| `post-add-repo` | After a repo is added to an existing lab |
| `post-remove-repo` | After a repo is removed from an existing lab |

### Hook locations

repolab searches two directories for each event, using the first executable script found:

1. **Lab-local:** `<lab-dir>/.repolab/hooks/<event>`
2. **Global:** `~/.config/repolab/hooks/<event>`

The script must have its executable bit set (`chmod +x`).

### Environment variables

Every hook receives:

| Variable | Value |
|---|---|
| `REPOLAB_LAB_NAME` | Name of the lab |
| `REPOLAB_LAB_DIR` | Absolute path to the lab directory |
| `REPOLAB_EVENT` | The event name (e.g., `post-create`) |

### Example

```bash
# Create a global post-create hook that opens the lab in your editor
mkdir -p ~/.config/repolab/hooks
cat > ~/.config/repolab/hooks/post-create << 'EOF'
#!/bin/sh
code "$REPOLAB_LAB_DIR"
EOF
chmod +x ~/.config/repolab/hooks/post-create
```

A non-zero exit code prints a warning to stderr but does not fail the primary operation.

## Configuration

Config lives at `~/.config/repolab/config.toml`:

```toml
labs_dir = "~/Labs"       # where labs are created
templates_dir = ""         # path to custom templates dir; empty = embedded only

[[repos]]
path = "/Users/you/Code/repo-a"

[[repos]]
path = "/Users/you/Code/repo-b"
```

Run `repolab init` to configure this interactively, or use `repolab config set` and
`repolab config repo add` to update individual values.

## Design

See [SPEC.md](SPEC.md) for design rationale and goals.
