# Safety Hardening: Path Containment and Transactional Repo Mutations

**Status:** Implemented (March 5, 2026)
**Priority:** P0
**Source:** `docs/reviews/2026-03-05/findings.md` (Findings #2 and #3)

## Summary

After adopting template-only execution, the highest remaining risks are:
1. path containment/trust gaps from template metadata and state files
2. non-transactional `AddRepo`/`RemoveRepo` behavior causing state/filesystem drift

This spec hardens these areas with explicit validation and rollback behavior.

## Goals

1. Guarantee worktree/script/state-relative paths cannot escape lab boundaries.
2. Ensure add/remove repo operations are failure-safe and recoverable.
3. Preserve or improve operator-facing error messages.

## Non-Goals

1. Replacing git CLI integration.
2. Redesigning `.repolab.yml` structure.
3. Implementing broader UX enhancements (`--repos` aliasing, preview parity, etc.).

## Design

## 1) Path validation and safe path joining

Introduce a shared helper in `internal/lab` (or a small `internal/pathutil` package):
- `safeJoin(base, rel string) (abs string, err error)`

Rules:
1. `rel` must be non-empty and not absolute.
2. `filepath.Clean(rel)` must not start with `..` or equal `..`.
3. Joined absolute path must remain under `base` (prefix check on cleaned absolute paths).

Apply to:
1. Create-time template worktree paths (`WorktreeDir`, env `WorktreeDir`).
2. Add/Remove/Teardown state-derived `WorktreePath`.
3. Safety-check path construction.

## 2) Template/state semantic validation

Add validation functions:
- `validateTemplateMeta(meta Meta) error`
- `validateState(s *State) error`

Validation minimums:
1. Template name/description required.
2. Single-env templates require valid `worktree_dir`.
3. Multi-env templates require non-empty unique environment names and valid per-env `worktree_dir`.
4. Every `RepoState.WorktreePath` must be valid relative path.

Call sites:
1. `readMeta(...)` before returning `Meta`.
2. `ReadState(...)` before returning parsed state.

## 3) Transactional `AddRepo`

Current issue: worktrees may be created before final state write; failures leave unmanaged worktrees.

Required behavior:
1. Track each created worktree/branch.
2. On any error after first mutation, rollback all new worktrees/branches for this operation.
3. Only return success after state write completes.

## 4) Recoverable `RemoveRepo`

Current issue: destructive operations can partially succeed, then state write is skipped.

Required behavior:
1. Use explicit per-repo operation tracking.
2. If partial failure occurs, return a dedicated recoverable error type (similar to teardown incomplete).
3. Persist a consistent state model:
   - Option A: write state incrementally after each successful repo removal.
   - Option B: write a “partial completion” state + retry guidance.

Recommendation: **Option A** for simpler operator mental model.

## Implementation Plan

1. Add validation and safe path helpers.
2. Wire validation into template/state loading paths.
3. Refactor `Create`, `CheckTeardownSafety`, `Teardown`, `AddRepo`, `RemoveRepo` to use safe joins.
4. Refactor `AddRepo` with rollback journal.
5. Refactor `RemoveRepo` with consistent partial-failure handling and updated error types.
6. Update command-layer messaging for new recoverable errors.

## Test Plan

Path tests:
1. Reject absolute `worktree_dir` and `../` traversal in template metadata.
2. Reject state with absolute or traversal `worktree_path`.
3. Assert operations fail before git mutation on invalid paths.

Transactionality tests:
1. Multi-env `AddRepo` fails in second env -> first env is rolled back.
2. `AddRepo` failure after worktree creation but before state write -> no unmanaged worktrees remain.
3. `RemoveRepo` partial failure returns recoverable error and leaves state internally consistent.

Regression tests:
1. Existing happy-path create/add/remove/teardown tests still pass.
2. `go test ./...` remains green.

## Acceptance Criteria

1. No lab lifecycle operation can operate on paths outside `labDir` due to metadata/state input.
2. `AddRepo` is atomic from user perspective (success or full rollback).
3. `RemoveRepo` failures are recoverable with consistent persisted state.
4. Error messages provide actionable retry instructions.

## Follow-on (P1) Backlog

After this spec:
1. Fix multi-env AGENTS preview parity.
2. Handle repo basename collisions in `--repos`.
3. Make user-template loading resilient to single-template parse failure.
4. Normalize repo paths in `repolab init`.
