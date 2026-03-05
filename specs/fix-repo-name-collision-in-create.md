# Fix Repo Name Collision in `lab create --repos`

**Status:** Complete (March 5, 2026)
**Priority:** P1
**Source:** `docs/reviews/2026-03-05/findings.md` (Finding #6)

## Summary

`--repos` resolution currently maps `basename -> path` and silently overwrites duplicates. If two registered repos share the same basename, selection can resolve to the wrong repository without warning.

## Goals

1. Make repo selection unambiguous and deterministic.
2. Fail fast when user input is ambiguous.
3. Preserve backward compatibility for unambiguous configurations.

## Non-Goals

1. Replacing repo registry format entirely.
2. Introducing fuzzy matching.
3. Changing interactive multi-select behavior in this phase.

## Design

1. During config load or `resolveRepos`, detect duplicate display names (`igit.RepoName(path)`).
2. On collision:
   1. Return a clear error listing colliding names and full paths.
   2. Provide remediation guidance.
3. Introduce stable unique aliases in config as follow-up option:
   1. Either required `name` field per repo.
   2. Or optional alias with fallback to basename when unique.
4. Update `resolveRepos` to match by alias/name and reject ambiguity.

## Implementation Plan

1. Add collision detection utility near config/repo resolution code.
2. Update `cmd/lab/create.go` `resolveRepos`.
3. Update `config repo add` validation to prevent adding ambiguous entries if no alias model is introduced.
4. Improve error messages with concrete path lists.

## Test Plan

1. Unit test: duplicate basename in config + `--repos name` -> explicit ambiguity error.
2. Unit test: unique names -> success and correct path mapping.
3. Unit test: mixed valid and unknown names -> preserves current unknown-name error behavior.

## Acceptance Criteria

1. No silent overwrite of same-name repos in `--repos` resolution.
2. Ambiguity produces actionable error output.
3. Existing unique-name setups continue to work.

## Implementation Summary

- Added `RepoDisplayName` and `ResolveRepoNames` to `internal/config/config.go`
- `ResolveRepoNames` builds a name→paths map and detects collisions before any lookup, returning an actionable error listing all colliding names and their full paths
- Simplified `cmd/lab/create.go:resolveRepos` to delegate to `config.ResolveRepoNames`
- Added 7 tests in `internal/config/resolve_test.go`: unique names, duplicate basename, duplicate detected even when not requested, unknown name, empty input, whitespace handling, and display name

