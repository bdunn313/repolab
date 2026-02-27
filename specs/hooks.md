# Lifecycle Hooks

## Status
**IMPLEMENTED** — 2026-02-27

### Completed
- `internal/hooks/hooks.go` — full implementation replacing the no-op stub
  - `Run()` searches lab-local then global config hooks dir, runs first executable found
  - `hookPaths()` returns candidates in priority order using `config.Dir()`
  - `isExecutable()` checks file exists, is regular file, and has execute bit set
  - `exec()` runs the script with `REPOLAB_LAB_NAME`, `REPOLAB_LAB_DIR`, `REPOLAB_EVENT` env vars; non-zero exit prints a warning to stderr but does not fail the lab lifecycle
- Builds cleanly; all `./internal/...` tests pass

### Remaining / Future Work
- `--no-hooks` flag on commands for debugging (optional quality-of-life)

### Also Completed (2026-02-27)
- `internal/hooks/hooks_test.go` — 11 unit tests covering:
  - `isExecutable`: missing file, non-executable file, executable file, directory
  - `hookPaths`: lab-local path is first, global fallback path present
  - `Run`: no hook found returns nil, lab-local hook is executed, env vars
    (`REPOLAB_LAB_NAME`, `REPOLAB_LAB_DIR`, `REPOLAB_EVENT`) are passed, non-zero
    exit returns nil (warning only), non-executable hook is silently skipped

---

`internal/hooks/hooks.go` previously existed with `Run(event, labPath string) error` stubbed as a no-op.
All call sites in `internal/lab/lab.go` already call `hooks.Run(...)` with the correct event names.

## Goal
Execute user-defined shell scripts at key points in the lab lifecycle so users can automate
custom workflows — e.g. running a headless Claude Code analysis before teardown.

## Hook Events (already defined as constants)
- `post-create`
- `pre-teardown`
- `post-teardown`
- `post-add-repo` *(add when lab-repo-management is implemented)*
- `post-remove-repo` *(add when lab-repo-management is implemented)*

## Hook Resolution Order
Look for hook scripts in the following locations, executing the first one found:

1. `<lab-dir>/.repolab/hooks/<event>` — lab-local hook (highest priority)
2. `~/.config/repolab/hooks/<event>` — global user hook

Scripts must be executable. They receive the following environment variables:
- `REPOLAB_LAB_NAME` — lab name
- `REPOLAB_LAB_DIR` — absolute path to the lab directory
- `REPOLAB_EVENT` — event name (e.g. `post-create`)

## Implementation Plan

### `internal/hooks/hooks.go`
Replace the no-op `Run` function:

```go
func Run(event, labPath string) error {
    candidates := hookPaths(event, labPath)
    for _, p := range candidates {
        if isExecutable(p) {
            return exec(p, labPath, event)
        }
    }
    return nil  // no hook configured, fine
}

func hookPaths(event, labPath string) []string {
    cfgDir, _ := config.Dir()
    return []string{
        filepath.Join(labPath, ".repolab", "hooks", event),
        filepath.Join(cfgDir, "hooks", event),
    }
}

func exec(scriptPath, labPath, event string) error {
    cmd := osexec.Command(scriptPath)
    cmd.Env = append(os.Environ(),
        "REPOLAB_LAB_DIR="+labPath,
        "REPOLAB_EVENT="+event,
        "REPOLAB_LAB_NAME="+filepath.Base(labPath),
    )
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    cmd.Dir = labPath
    return cmd.Run()
}
```

### Hook Script Example
```bash
#!/bin/bash
# ~/.config/repolab/hooks/pre-teardown
# Run a final Claude Code analysis before the lab is torn down

echo "Running pre-teardown analysis for $REPOLAB_LAB_NAME..."
cd "$REPOLAB_LAB_DIR"
# claude --headless "Summarize findings into analysis/summary.md"
```

## Key Files
- `internal/hooks/hooks.go` — replace stub with real implementation
- `internal/config/config.go` — import `Dir()` from here to find global hooks path

## Notes
- Hooks should be opt-in and silent when not present (current behavior is correct)
- Non-zero exit from a hook should be surfaced as a warning, not a fatal error,
  so a broken hook doesn't leave the system in a bad state (especially for teardown)
- Consider `--no-hooks` flag on commands for debugging
