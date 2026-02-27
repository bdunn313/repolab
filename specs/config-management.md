# Config Management Commands

## Status
Config is read/written by `internal/config/config.go` and initially set via `repolab init`.
There are no commands for modifying the config after the initial setup without re-running `init`.

## Goal
Give users convenient CLI commands to manage their registered repos and settings
without re-running the full interactive `init` flow.

## Commands to Add

### `repolab config show`
Print the current config as TOML (or human-readable table).

```
Labs directory:   /Users/brad/Labs
Templates dir:    (using built-in)

Registered repos:
  1.  /Users/brad/Code/repo-a
  2.  /Users/brad/Code/repo-b
```

### `repolab config repo add <path>`
Add a repo to the registered repos list.
- Validate the path exists and looks like a git repo (`<path>/.git` exists)
- Warn (but don't block) if it's not a git repo
- Append to `[[repos]]` in config and save

### `repolab config repo list`
List all registered repos. (Also surfaced in `config show`, but useful standalone.)

### `repolab config repo remove`
Interactive `huh` select to pick a registered repo to remove.
- Does NOT remove worktrees; only removes from the global registry
- Warn if the repo is currently used in any active lab

### `repolab config set <key> <value>`
Set a scalar config value, e.g.:
```
repolab config set labs_dir ~/Projects/Labs
repolab config set templates_dir ~/.config/repolab/templates
```
Supported keys: `labs_dir`, `templates_dir`

## Structure

```
cmd/
└── config/
    ├── config.go         # parent "config" subcommand
    ├── show.go
    └── repo/
        ├── repo.go       # parent "config repo" subcommand
        ├── add.go
        ├── list.go
        └── remove.go
```

Register `config.Cmd` in `cmd/root.go`.

## Key Files
- `cmd/root.go` — add `rootCmd.AddCommand(config.Cmd)`
- `internal/config/config.go` — add helper: `AddRepo(path string)`, `RemoveRepo(path string)` that load+mutate+save
- New `cmd/config/` package

## Notes
- `repolab init` can remain as the recommended first-run experience
- These commands are for day-to-day repo list maintenance
- When removing a repo, check open labs by scanning `labsDir` for any `.repolab.yml` that references it
