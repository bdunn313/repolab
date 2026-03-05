# Harden User Template Discovery Against Single-Template Failures

**Status:** Proposed (March 5, 2026)
**Priority:** P1
**Source:** `docs/reviews/2026-03-05/findings.md` (Finding #7)

## Summary

Template enumeration currently aborts on the first malformed user template. One broken template can block `template list` and any workflow that depends on listing templates.

## Goals

1. Continue loading valid templates when one template is malformed.
2. Surface clear warnings for skipped templates.
3. Preserve strict validation semantics for each loaded template.

## Non-Goals

1. Accepting invalid templates.
2. Silently ignoring errors.
3. Changing embedded template handling.

## Design

1. Modify user-template discovery to accumulate per-template errors instead of returning immediately.
2. Return:
   1. valid templates list
   2. warning payload describing skipped templates and causes
3. Decide warning transport:
   1. Option A: extend API return signature.
   2. Option B: typed warning error that includes partial results.
4. CLI commands that list/select templates should display warnings and proceed with valid templates.

## Implementation Plan

1. Refactor `listUserDir` to continue on `readMeta` failure and collect diagnostics.
2. Update `List` and `FindByName` call paths to handle partial-success model.
3. Update command-layer output to print concise warnings.
4. Ensure failing template names and error reasons are included.

## Test Plan

1. Unit test: one valid + one invalid user template -> valid template still returned.
2. Unit test: all invalid templates -> returns empty list plus warnings and sensible command error message where needed.
3. Regression test: embedded templates still list when user dir contains malformed template.

## Acceptance Criteria

1. A malformed user template no longer blocks discovery of other templates.
2. Users are informed which templates were skipped and why.
3. Existing valid-template flows remain unchanged.

