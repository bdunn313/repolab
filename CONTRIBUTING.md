# Contributing to repolab

Thanks for considering a contribution. This is a small, solo-maintained CLI tool, so the
process is intentionally lightweight.

## Development

```bash
go build -o repolab .
go test ./internal/...
```

`cmd/` packages are not unit-tested (the `huh` TUI interaction isn't easily testable) —
put logic in `internal/` where it can be tested, and keep `cmd/` as thin orchestration.
See `CLAUDE.md` for the full package layout and conventions.

## Project planning

This project uses spec-driven development. `SPEC.md` at the repo root is the single
source of truth for goals, constraints, invariants, and planned/completed work. If you're
proposing a non-trivial change, check `SPEC.md` first to see if it's already planned or
conflicts with an existing invariant (`§V`).

The spec workflow (writing/amending `SPEC.md`, building against it, checking for drift,
backpropagating bugs into invariants) is driven by the [cavekit](https://github.com/JuliusBrussee/cavekit)
skill set for Claude Code / compatible agents — see `.agents/skills/FORMAT.md` for the
caveman encoding rules used throughout `SPEC.md`. Local copies of these skills are vendored
in-repo under `.claude/skills/` and `.agents/skills/` (tracked in `skills-lock.json`), so
you don't need to install anything separately to use them with a compatible agent.

You don't need an AI agent to contribute — reading `SPEC.md` directly and opening a plain
PR works fine too.

## Submitting changes

1. Fork the repo and create a branch off `main`.
2. Make your change, with tests for anything in `internal/`.
3. Ensure `go test ./internal/...` passes — CI will also run this on your PR.
4. Open a PR with a clear description of the "why," not just the "what."

## Reporting bugs

Open a GitHub issue with steps to reproduce, expected vs. actual behavior, and your OS/Go
version. If you can point at the relevant `§V` invariant that should have caught it, even
better.

## Questions

Open an issue — there's no separate chat/forum for this project.
