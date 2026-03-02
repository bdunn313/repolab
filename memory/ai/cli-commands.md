# repolab — CLI Command Tree

## Command Structure

```mermaid
graph LR
    repolab["repolab"] --> init["init\nInteractive first-run setup\n(huh TUI wizard)"]

    repolab --> lab["lab"]
    lab --> lab_create["create [name]\nTUI: select repos + template\nPreview AGENTS.md before confirming"]
    lab --> lab_list["list\nShow all labs in labs_dir"]
    lab --> lab_teardown["teardown <name>\n--force to skip safety checks\nWarns about dirty worktrees"]
    lab --> lab_repos["repos <name>\nList repos in a lab\n(shows staleness warnings)"]
    lab --> lab_add["add-repo <lab> <path>\nAdd repo to existing lab"]
    lab --> lab_remove["remove-repo <lab> <repo...>\n--force to skip safety checks"]

    repolab --> template["template"]
    template --> tpl_list["list\nShow available templates\n(embedded + user dir)"]
    template --> tpl_preview["preview <name>\nPrint raw AGENTS.md content"]
    template --> tpl_new["new <name>\nScaffold new user template\n--base=<name> --dir=<path>"]

    repolab --> config["config"]
    config --> cfg_show["show\nPrint current config"]
    config --> cfg_set["set <key> <value>\nUpdate a config key"]
    config --> cfg_repo["repo"]
    cfg_repo --> repo_add["add <path>"]
    cfg_repo --> repo_list["list"]
    cfg_repo --> repo_remove["remove <path>"]
```

## Key Flags

| Command | Flag | Effect |
|---|---|---|
| `lab teardown` | `--force / -f` | Skip safety checks, remove even with uncommitted work |
| `lab remove-repo` | `--force / -f` | Skip safety checks for the removed repo's worktree |
| `template new` | `--base` | Name of template to copy as starting point |
| `template new` | `--dir` | Destination directory (defaults to user templates_dir) |

## TUI Libraries

- **huh** (charmbracelet) — forms for `init`, `lab create`, `lab teardown` confirmations
- **lipgloss** (charmbracelet) — styled output (warnings in yellow, success in green, errors in red)

## Config File

`~/.config/repolab/config.toml` (viper-backed TOML)

```toml
labs_dir = "~/Labs"
templates_dir = ""        # empty = embedded templates only

[[repos]]
path = "/abs/path/to/repo-a"

[[repos]]
path = "/abs/path/to/repo-b"
```
