# Fix: Error Aggregation Loses Type Information

## Status
DONE

## Summary
Replaced both `fmt.Errorf("...: %v", errs)` calls in `Teardown` and `RemoveRepo` with `fmt.Errorf("...: %w", errors.Join(errs...))`. This preserves individual error types so callers can use `errors.As`/`errors.Is`, produces readable newline-separated output, and is consistent with the project's use of `%w` for wrappable errors. Added `"errors"` to the imports in `lab.go`. Go 1.23 confirmed in `go.mod`.

## Overview

`lab.Teardown` and `lab.RemoveRepo` collect multiple errors into a `[]error` slice and
return them flattened into a single string via `fmt.Errorf("%v", errs)`:

```go
if len(errs) > 0 {
    return fmt.Errorf("teardown encountered errors: %v", errs)
}
```

This approach:
- Loses individual error types — callers cannot use `errors.As` or `errors.Is`
- Renders as `[err1 err2]` (Go's default `[]error` format) which is hard to read
- Is inconsistent with the project's existing use of `%w` for wrappable errors elsewhere

The project already targets a modern Go version (`go.mod` can be checked), so
`errors.Join` (available since Go 1.20) is available.

## What Needs to Change

### `internal/lab/lab.go` — `Teardown` and `RemoveRepo`

Replace both `fmt.Errorf("...: %v", errs)` calls with `errors.Join`:

```go
// Before:
return fmt.Errorf("teardown encountered errors: %v", errs)

// After:
return fmt.Errorf("teardown encountered errors:\n%w", errors.Join(errs...))
```

Or, if the wrapping context is important to preserve separately:

```go
joined := errors.Join(errs...)
return fmt.Errorf("teardown encountered errors: %w", joined)
```

Add `"errors"` to the import block (it is already available in the standard library;
no new dependencies are introduced).

### Verify Go version in `go.mod`

Confirm `go 1.20` or later is declared. If the project is on an older version, either
update the `go` directive (preferred) or use a simple joined string with `\n` separators
and `%w` wrapping for the last error as a fallback.

## Tests

No new tests required. Existing teardown and remove-repo error paths can be verified by
checking that `errors.As` or `errors.Is` correctly unwraps individual errors from the
joined result. Add assertions to any new tests written for `fix-teardown-state-on-error.md`
or `test-lab-core.md` that inspect error types.

## Out of Scope

- Changing the overall error-handling philosophy (errors are still collected in a loop and
  returned together — this spec only changes the return format)
- Changing how `ErrUnsafeWorktrees` is structured (it already has a well-typed `Statuses`
  field and is handled separately)
