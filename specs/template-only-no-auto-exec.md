# Template-Only Model (Remove Automatic Hooks and post_init)

**Status:** Completed (March 5, 2026)
**Priority:** P0
**Source:** `docs/reviews/2026-03-05/README.md`, `docs/reviews/2026-03-05/findings.md`

## Summary

Adopt a template-only lifecycle model:
- no automatic lifecycle hooks
- no automatic `post_init` execution
- scripts remain as generated artifacts and are run manually by developers after review

This reduces surprise code execution and better supports agentic workflows with explicit human control.

## Goals

1. Eliminate automatic script execution from lab lifecycle operations.
2. Keep template rendering behavior (files and scripts still rendered/copied).
3. Provide clear migration behavior for templates that still declare `post_init`.
4. Update docs and tests to match the new execution model.

## Non-Goals

1. Reworking template file rendering syntax.
2. Changing git worktree lifecycle semantics.
3. Solving path containment and transactionality issues (covered by separate safety spec).

## Design Decisions

1. Remove lifecycle hooks entirely from runtime.
2. Treat `post_init` as unsupported metadata.
3. Fail template loading when `post_init` is set with a clear migration error:
   - “`post_init` is no longer supported; run setup scripts manually after lab creation.”

Rationale: failing fast avoids silent behavioral changes and forces explicit migration.

## Implementation Summary (Completed)

### 1) Removed runtime hook execution

- In `internal/lab/lab.go`, remove calls to:
  - `hooks.Run(hooks.EventPostCreate, ...)`
  - `hooks.Run(hooks.EventPreTeardown, ...)`
  - `hooks.Run(hooks.EventPostTeardown, ...)`
  - `hooks.Run(hooks.EventPostAddRepo, ...)`
  - `hooks.Run(hooks.EventPostRemoveRepo, ...)`
- Remove hooks import from `internal/lab/lab.go`.

### 2) Removed automatic post-init execution

- In `internal/lab/lab.go`:
  - remove `runPostInit(...)`
  - remove `os/exec` dependency
  - remove the create-time `post_init` call path

### 3) Disabled `post_init` in templates

- In `internal/template/template.go`:
  - keep parsing `post_init` to detect legacy templates
  - add validation in `readMeta` to reject non-empty `post_init` with clear error
  - remove special render-path handling that copied `post_init` script with executable mode

### 4) Removed hooks package

- Delete `internal/hooks/hooks.go` and `internal/hooks/hooks_test.go`.
- Remove any remaining imports/usage across the tree.

### 5) Updated CLI/docs and tests

- Update `README.md` and `docs/templates.md`:
  - remove lifecycle hooks section
  - remove `post_init` field from supported metadata
  - add “manual script execution” guidance after lab creation
- Updated tests to remove obsolete hook/post-init execution assertions and verify `post_init` rejection.
- Validation run: `go test ./...` passed.

## Test Plan

1. Update/remove tests that assert hooks are executed.
2. Add template metadata tests:
   - template with `post_init` fails load with expected error.
3. Ensure `go test ./...` passes after cleanup.

## Acceptance Criteria

1. No runtime paths execute scripts automatically during create/teardown/add/remove.
2. Templates with `post_init` are rejected with actionable error text.
3. Documentation no longer advertises hooks or `post_init`.
4. Full test suite passes.

## Migration Notes

For templates currently using `post_init`:
1. keep the script file in the template if useful
2. remove `post_init` from `.repolab.tpl.yml`
3. run the script manually after `repolab lab create`
