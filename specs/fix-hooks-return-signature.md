# Fix: `hooks.Run` Return Signature Misrepresents Behaviour

## Status
DONE

## Summary
Changed `Run` and `exec` from returning `error` to void. Renamed `exec` → `execHook` to avoid shadowing the `os/exec` import alias. Removed all `_ = hooks.Run(...)` assignments in `lab.go`. Updated `hooks_test.go`: tests that checked the nil error return now call `Run(...)` directly and verify side effects; `TestRun_NonZeroExitReturnsNil` renamed to `TestRun_NonZeroExitDoesNotPanic` to reflect that the void signature makes the contract explicit in the type system.

## Overview

`hooks.Run` is declared as returning `error`, but it never does — non-zero hook exit is
printed as a warning to stderr and the function always returns `nil`:

```go
func Run(event, labPath string) error {
    for _, p := range hookPaths(event, labPath) {
        if isExecutable(p) {
            return exec(p, labPath, event)
        }
    }
    return nil
}

func exec(...) error {
    if err := cmd.Run(); err != nil {
        fmt.Fprintf(os.Stderr, "warning: hook %q exited with error: %v\n", event, err)
    }
    return nil  // always nil
}
```

All 8 call sites suppress the return value with `_ = hooks.Run(...)`. This is noise that
obscures genuine ignored errors elsewhere in the codebase and makes the contract unclear:
readers must trace into `exec` to discover that errors never propagate.

## What Needs to Change

### `internal/hooks/hooks.go`

Change `Run` and `exec` to return nothing:

```go
func Run(event, labPath string) {
    for _, p := range hookPaths(event, labPath) {
        if isExecutable(p) {
            execHook(p, labPath, event)
            return
        }
    }
}

func execHook(scriptPath, labPath, event string) {
    cmd := osexec.Command(scriptPath)
    // ... same setup ...
    if err := cmd.Run(); err != nil {
        fmt.Fprintf(os.Stderr, "warning: hook %q exited with error: %v\n", event, err)
    }
}
```

Rename `exec` to `execHook` to avoid shadowing the stdlib `os/exec` import alias.

### All call sites in `internal/lab/lab.go`

Remove the `_ =` assignments:

```go
// Before:
_ = hooks.Run(hooks.EventPostCreate, labDir)

// After:
hooks.Run(hooks.EventPostCreate, labDir)
```

### `internal/hooks/hooks_test.go`

Update any tests that currently assert on the return value of `Run`. The existing tests
that check `Run(...)` returns nil should be converted to just call `Run(...)` and verify
side effects (stdout/stderr, file creation) rather than the return value.

## Tests

No new tests needed. Update existing tests in `hooks_test.go` to match the new void
signature. All 11 existing hook tests should continue to pass.

## Out of Scope

- Making hooks blocking or surfacing their exit codes to callers — the "hooks never fail
  the primary operation" contract is intentional and should be preserved; this change
  just makes that contract explicit in the type system.
