# A/B Test — Agentic Workflow Harness

## Status
**DONE** — 2026-02-28

## Summary

Implemented as a pure template addition — no Go codebase changes needed.

- `internal/template/templates/ab-test/.repolab.tpl.yml` — added `post_init: scripts/setup.sh`
- `internal/template/templates/ab-test/scripts/setup.sh` — post_init script; `chmod +x scripts/*.sh` so all helpers become executable at lab creation
- `internal/template/templates/ab-test/scripts/run-agents.sh` — full harness with headless mode (parallel background processes + log capture + summary table) and tmux mode (detached session with one window per env); lab name and repo list rendered by `text/template` at creation time
- `internal/template/templates/ab-test/mise.toml` — `run-claude`, `run-gemini`, and `run-tmux` tasks
- `internal/template/template_test.go` — three tests: `TestAbTestTemplate_PostInitIsSetupSh`, `TestAbTestTemplate_RunAgentsRendersLabName` (strengthened to also assert no raw `{{` in rendered output), `TestAbTestTemplate_SetupShIsVerbatim`

## Overview

Add `scripts/run-agents.sh` to the `ab-test` embedded template. The script lets a user kick
off the same prompt against the `env-a` and `env-b` worktrees simultaneously — either
headlessly (background processes with log capture) or in tmux (one window per environment
for headed, interactive agent sessions).

This is a pure template addition — no changes to the repolab Go codebase are needed.

---

## Background: Current ab-test Template State

```
<lab>/
├── AGENTS.md               # rendered at lab create with env/repo info
├── .repolab.yml            # lab state (name, repos, environments, branches)
├── env-a/
│   └── repos/
│       └── <repo>/         # git worktree on branch repolab/<lab>/a/<repo>
├── env-b/
│   └── repos/
│       └── <repo>/         # git worktree on branch repolab/<lab>/b/<repo>
└── scratch/                # notes, logs, outputs that span both envs
```

The template's `.repolab.tpl.yml` already declares two environments (`a`, `b`). Template
files are rendered through Go's `text/template` at creation time, so scripts can embed
rendered values — e.g. `LAB_NAME="{{.LabName}}"` — without any special handling.

---

## Files to Add to the ab-test Template

```
internal/template/templates/ab-test/
├── scripts/
│   ├── setup.sh            # post_init: chmod +x all helper scripts
│   └── run-agents.sh       # agentic harness (this spec)
└── mise.toml               # new: adds agent task shortcuts
```

The `.repolab.tpl.yml` must be updated to declare `post_init: scripts/setup.sh` so the
helper scripts are made executable at lab creation time.

---

## `scripts/setup.sh` (post_init)

A minimal script that runs once via the `post_init` mechanism after the lab directory is
created. Its sole job is to make all helper scripts executable.

```bash
#!/usr/bin/env bash
set -euo pipefail
chmod +x "$(dirname "$0")"/*.sh
echo "repolab: ab-test scripts are ready in scripts/"
```

Because `post_init` writes the file with `0o755` permissions, `setup.sh` itself runs
without a prior `chmod`. All other scripts in `scripts/` start as `0o644` (normal template
output) and are made executable by `setup.sh`.

---

## `scripts/run-agents.sh`

### Interface

```
Usage: scripts/run-agents.sh [OPTIONS] -- PROMPT

Options:
  -a, --agent <name>    Agent to use: claude (default), codex, gemini
  -r, --repo <name>     Target repo inside each env (default: first repo found)
  -t, --tmux            Start agents in a new tmux session (headed mode)
  -s, --session <name>  tmux session name (default: repolab-<lab-name>)
  -h, --help            Print this help and exit

Environment variables:
  REPOLAB_AGENT         Overrides --agent flag
  REPOLAB_LAB_DIR       Set automatically by post_init; falls back to script location

Examples:
  # Headless: run both envs in background, log output to scratch/
  scripts/run-agents.sh -- "Refactor the auth module to use JWT"

  # Headless with a specific agent and repo
  scripts/run-agents.sh --agent gemini --repo my-service -- "Add unit tests"

  # Tmux: open two windows and start claude interactively in each
  scripts/run-agents.sh --tmux -- "Implement the retry logic"
```

### Headless Mode (first iteration)

1. Derive the lab root from the script's own path (`SCRIPT_DIR/../..`)
2. Locate the target repo directory in each environment:
   `env-a/repos/<repo>/` and `env-b/repos/<repo>/`
3. Spawn one background subshell per environment; each runs the agent command inside
   the appropriate repo directory
4. Redirect stdout+stderr to timestamped log files under `scratch/`:
   `scratch/run-<YYYYMMDD-HHMMSS>-a.log` and `scratch/run-<YYYYMMDD-HHMMSS>-b.log`
5. `wait` on both PIDs, capture exit codes
6. Print a summary table: environment → log path → exit code

### Tmux Mode (headed/interactive)

1. Check that `tmux` is available; exit with a helpful message if not
2. Derive the session name (flag or `repolab-<lab-name>`)
3. If the session already exists, attach and exit — do not recreate
4. Create the session detached: `tmux new-session -d -s <session> -n env-a`
5. For each environment:
   - Create a window named after the environment (env-a already exists from step 4)
   - `send-keys` the `cd` command into the target repo directory, followed by Enter
   - `send-keys` the headed agent command (no prompt flag), followed by Enter
   - If a `--` PROMPT was given, optionally `send-keys` the prompt text after a short
     `sleep 1` to allow the agent to start — this is best-effort and agent-specific
6. If running inside tmux already: `tmux switch-client -t <session>`
   Otherwise: `tmux attach-session -t <session>`

```
┌─────────────────────────────────────────────────────────────┐
│ tmux session: repolab-<lab-name>                            │
├────────────────────────┬────────────────────────────────────┤
│ window: env-a          │ window: env-b                      │
│                        │                                    │
│  $ cd env-a/repos/svc  │  $ cd env-b/repos/svc             │
│  $ claude              │  $ claude                          │
│  >                     │  >                                 │
└────────────────────────┴────────────────────────────────────┘
```

### Agent Dispatch Table

| Agent flag | Headless command | Headed command | Notes |
|-----------|-----------------|----------------|-------|
| `claude` | `claude --print "$PROMPT"` | `claude` | Default |
| `codex` | `codex "$PROMPT"` | `codex` | OpenAI Codex CLI |
| `gemini` | `gemini -p "$PROMPT"` | `gemini` | Google Gemini CLI |

The script should validate that the chosen agent binary is on `PATH` before spawning
anything, and print a clear error if not found.

### Template Variables Rendered at Creation Time

Because the script is rendered through `text/template`, it can embed lab-specific values
so no parsing of `.repolab.yml` is required at runtime:

```bash
# Embedded at lab creation by the template engine:
LAB_NAME="{{.LabName}}"
REPOS=({{range (index .Environments 0).Repos}}"{{.Name}}" {{end}})
```

This keeps the runtime script simple — no YAML parsing dependency.

### Multi-Repo Handling

When multiple repos are present in each environment:
- Default (`--repo` not given): iterate all repos and run the agent in each repo
  directory sequentially within each environment's background process
- `--repo <name>` given: target only that repo

---

## `mise.toml` Additions

Add tasks to the ab-test template's `mise.toml` as shortcuts to the harness:

```toml
[env]
LAB_NAME = "{{.LabName}}"

[tasks.run-claude]
description = "Run Claude Code in both A/B environments (headless). Pass PROMPT=... or use -- PROMPT"
run = "scripts/run-agents.sh --agent claude -- $PROMPT"

[tasks.run-gemini]
description = "Run Gemini CLI in both A/B environments (headless). Pass PROMPT=..."
run = "scripts/run-agents.sh --agent gemini -- $PROMPT"

[tasks.run-tmux]
description = "Open both A/B environments in a tmux session with the chosen agent. Pass AGENT=... PROMPT=..."
run = "scripts/run-agents.sh --agent ${AGENT:-claude} --tmux -- $PROMPT"
```

---

## `.repolab.tpl.yml` Update

```yaml
name: ab-test
description: "A/B comparison lab — two isolated worktrees per repo for side-by-side experiments"
post_init: "scripts/setup.sh"
environments:
  - name: a
    worktree_dir: "env-a/repos"
  - name: b
    worktree_dir: "env-b/repos"
```

---

## Sequence Diagram — Headless Mode

```mermaid
sequenceDiagram
    participant U as User
    participant H as run-agents.sh
    participant A as env-a/repos/<repo>
    participant B as env-b/repos/<repo>
    participant S as scratch/

    U->>H: ./scripts/run-agents.sh --agent claude -- "prompt"
    H->>H: validate agent on PATH
    H->>H: resolve repo dirs from embedded LAB vars
    par
        H->>A: spawn: claude --print "prompt" > run-<ts>-a.log &
    and
        H->>B: spawn: claude --print "prompt" > run-<ts>-b.log &
    end
    H->>H: wait for both PIDs
    H->>S: scratch/run-<ts>-a.log
    H->>S: scratch/run-<ts>-b.log
    H->>U: summary table (env | log | exit code)
```

---

## Sequence Diagram — Tmux Mode

```mermaid
sequenceDiagram
    participant U as User
    participant H as run-agents.sh
    participant T as tmux

    U->>H: ./scripts/run-agents.sh --tmux -- "prompt"
    H->>T: tmux new-session -d -s repolab-<lab>
    H->>T: new-window env-a, send-keys: cd + claude
    H->>T: new-window env-b, send-keys: cd + claude
    alt prompt provided
        H->>T: send-keys prompt text to each window (best-effort)
    end
    H->>T: attach-session / switch-client
    T->>U: interactive tmux session with env-a and env-b windows
```

---

## Implementation Notes

- Keep the script POSIX-compatible (`#!/usr/bin/env bash`); avoid bashisms that don't
  work on macOS's default bash 3.x — use `#!/usr/bin/env bash` and target bash 4+
  via mise if needed
- The `--` separator before the prompt is required to prevent the prompt from being
  parsed as a flag (prompts often start with `-` or contain special characters)
- Headless mode should handle the case where the agent exits non-zero — log the failure
  but still wait for the other environment to finish
- Tmux mode should warn if `$TMUX` is not set (user is not inside tmux) and print the
  attach command before exec'ing it, so it's clear what happened

## Out of Scope

- Streaming output in headless mode (logs captured post-hoc)
- Parallel multi-repo runs (sequential within each env's background process)
- Agent authentication / API key management (assumed already configured)
- Windows / PowerShell support
