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

- `{{.LabName}}` — the lab name
- `{{.Date}}` — ISO 8601 creation date
- `{{.Repos}}` — slice of repos, each with `.Name`, `.Path`, `.WorktreePath`, `.Branch`

### Built-in templates

- **multi-repo** — the default template; creates an AGENTS.md describing all repos and
  their worktree locations, plus scratch directories for notes and analysis

### Custom templates

1. Create a directory anywhere on disk (e.g., `~/.config/repolab/templates/my-template/`)
2. Add a `.repolab.tpl.yml` file:
   ```yaml
   name: my-template
   description: My custom template
   worktree_dir: repos
   ```
3. Add any other files you want rendered into new labs
4. Set `templates_dir` in your config to point to the parent directory

## Teardown safety

`repolab lab teardown` and `repolab lab remove-repo` check each worktree for potential data
loss before removing it:

- Uncommitted changes
- Branch never pushed to a remote
- Commits not yet merged into the default branch
- Commits on the remote not yet pulled locally

When any of these conditions are detected, the command displays a per-repo warning and prompts
for confirmation before proceeding. Pass `--force` / `-f` to skip all checks.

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

Run `repolab init` to configure this interactively.

## Design

See [SPEC.md](SPEC.md) for design rationale and goals.
