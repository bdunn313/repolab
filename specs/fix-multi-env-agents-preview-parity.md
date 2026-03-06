# Fix Multi-Environment AGENTS Preview Parity

**Status:** Complete (March 6, 2026)
**Priority:** P1
**Source:** `docs/reviews/2026-03-05/findings.md` (Finding #5)

## Summary

`repolab lab create` currently builds AGENTS preview variables using only single-environment semantics. For templates that define `environments`, preview output can differ from the files produced during lab creation.

## Goals

1. Make AGENTS preview render with the same data model used by `internal/lab.Create`.
2. Prevent preview/create divergence for both single-env and multi-env templates.
3. Keep CLI behavior and flags unchanged.

## Non-Goals

1. Redesigning template variable names.
2. Adding new preview commands.
3. Changing lab creation logic.

## Design

1. Add a shared helper to build template vars from selected repos and template metadata.
2. Use this helper in:
   1. `cmd/lab/create.go` preview path.
   2. `internal/lab/lab.go` creation path (or a thin adapter) to avoid drift.
3. In multi-env mode:
   1. Populate `Vars.Environments` with per-env repos and branch names.
   2. Keep `Vars.Repos` empty/nil.
4. In single-env mode:
   1. Populate `Vars.Repos`.
   2. Keep `Vars.Environments` empty.

## Implementation Plan

1. Extract var-building logic into a shared function (package location chosen to avoid import cycles).
2. Replace inline preview var construction in `cmd/lab/create.go`.
3. Update create path to reuse the same logic where practical.
4. Keep path generation logic consistent with `pathutil.SafeJoin` expectations (relative worktree paths).

## Test Plan

1. Add/extend tests for preview variable generation:
   1. single-env template -> `Repos` populated, `Environments` empty.
   2. multi-env template -> `Environments` populated with expected repo/worktree/branch values.
2. Add a parity test asserting preview AGENTS render equals created AGENTS content for the same inputs.

## Acceptance Criteria

1. Preview output matches created AGENTS output for multi-env templates.
2. Existing single-env preview behavior remains correct.
3. Tests cover both modes and pass in `go test ./...`.

## Implementation Summary

- Added `BuildVars` in `internal/lab/vars.go` as the single source of truth for building template variables, handling both single-env (`Vars.Repos`) and multi-env (`Vars.Environments`) modes
- Replaced inline preview var construction in `cmd/lab/create.go` with a call to `ilab.BuildVars`, fixing the bug where multi-env templates always rendered with single-env semantics
- Updated `internal/lab/lab.go` Create to use `BuildVars` for its render call, removing duplicated `repoVars`/`envVars` variables and ensuring create and preview can never drift
- Added 3 tests in `internal/lab/vars_test.go`: single-env populates Repos, multi-env populates Environments, and a parity test verifying multi-env vars match the create data model
