# Normalize Repo Paths in `repolab init`

**Status:** Complete (March 6, 2026)
**Priority:** P2
**Source:** `docs/reviews/2026-03-05/findings.md` (Finding #8)

## Summary

`repolab init` currently stores repo paths as entered (after `~` expansion), while `config repo add` normalizes to absolute paths. This inconsistency can produce context-dependent relative entries and duplicate logical repos.

## Goals

1. Ensure repo paths stored by `init` and `config repo add` follow the same normalization rules.
2. Reduce duplicate/ambiguous registry entries.
3. Keep init UX unchanged.

## Non-Goals

1. Migrating all existing configs automatically.
2. Introducing repository identity beyond normalized path.
3. Changing prompt flow in init.

## Design

1. In `cmd/init.go`, normalize each entered repo path:
   1. expand `~`
   2. resolve absolute path with `filepath.Abs`
   3. optionally canonicalize with `filepath.EvalSymlinks` when path exists
2. Use normalized path for:
   1. repo existence and git checks
   2. persisted config entry
3. Deduplicate within the same init session based on normalized path.

## Implementation Plan

1. Add a small normalization helper shared by init/add if practical.
2. Apply normalization before validation and append in `runInit`.
3. Add duplicate checks during init entry loop.
4. Update docs/help text if needed.

## Test Plan

1. Unit test: relative path input in init stores absolute path.
2. Unit test: `~/repo` input stores expanded absolute path.
3. Unit test: duplicate inputs resolving to same absolute path are not duplicated.
4. Regression test: non-existent path confirmation behavior still works.

## Acceptance Criteria

1. `init` and `config repo add` persist paths in the same normalized form.
2. Relative path persistence from init is eliminated.
3. Existing init flow remains interactive and predictable.

## Completion Summary

Added `pathutil.NormalizePath()` — a shared helper that expands `~`, resolves to absolute
via `filepath.Abs`, and canonicalizes symlinks via `filepath.EvalSymlinks` when the path
exists. Both `cmd/init.go` and `cmd/config/repo/add.go` now use this function, ensuring
consistent path storage. Init also gained duplicate detection: repos already in the config
(including those added earlier in the same session) are skipped with a message. Labs and
templates directory paths entered during init are also normalized. Tests cover empty input,
relative→absolute, tilde expansion, symlink resolution, duplicate normalization, and
non-existent paths.

