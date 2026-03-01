# A/B Test — Environment Comparison Tools

## Status
**DONE** — 2026-02-28

## Summary

Implemented as a pure template addition — no Go codebase changes needed.

- `internal/template/templates/ab-test/scripts/diff-envs.sh` — generates a three-section unified diff (env-a changes, env-b changes, env-a vs env-b) relative to the merge-base; supports `--repo` and `--output` flags; writes to `scratch/diff-<ts>-<repo>.diff`
- `internal/template/templates/ab-test/scripts/compare-logs.sh` — outputs a side-by-side commit log for both environments since the merge-base; supports `--repo` and `--count` flags; writes to `scratch/logs-<ts>-<repo>.txt`
- `internal/template/templates/ab-test/scripts/compare-tests.sh` — runs an arbitrary test command in both env-a and env-b in parallel, captures output, diffs results; supports `--repo` flag; writes to `scratch/tests-<ts>-<repo>-{a,b}.txt` and `scratch/tests-<ts>-<repo>.diff`
- `internal/template/templates/ab-test/mise.toml` — added four tasks: `diff-envs`, `compare-logs`, `compare-tests`, and `compare-all`; the `compare-all` task uses `{{range}}` to embed all repo names at lab creation time (no runtime YAML parsing)
- `internal/template/template_test.go` — seven tests: `TestAbTestTemplate_ComparisonScriptsExist` (all three scripts rendered), `TestAbTestTemplate_DiffEnvsRendersLabName` (LAB_NAME and repo name substituted), `TestAbTestTemplate_MiseTomlHasComparisonTasks` (all four tasks present), `TestAbTestTemplate_CompareAllRendersRepos` ({{range}} rendered, no raw template syntax in output), `TestAbTestTemplate_CompareLogsRendersLabName` (LAB_NAME and REPOS rendered, no raw `{{`), `TestAbTestTemplate_CompareTestsRendersLabName` (same for compare-tests.sh), `TestAbTestTemplate_MultiRepoVarsRendered` (multi-repo lab: all four scripts contain both repo names and no raw `{{`; compare-all mise task contains both `--repo` flags)

## Overview

Add a suite of comparison scripts and mise tasks to the `ab-test` embedded template.
These tools make it easy to perform high-level, structured comparisons between the
`env-a` and `env-b` solutions after agents have run — covering code diffs, commit
history, test results, and file-level statistics.

This is a pure template addition — no changes to the repolab Go codebase are needed.

---

## Background

After an agentic run (see `ab-test-agent-harness.md`) both environments contain
independent changes on separate branches. The natural next question is: *how are they
different?* The comparison tools answer that without requiring the user to manually
`cd` between directories and run git commands.

All comparison output goes to `scratch/` so nothing ever touches the worktrees
themselves.

---

## Files to Add to the ab-test Template

```
internal/template/templates/ab-test/
├── scripts/
│   ├── setup.sh            # post_init (see harness spec); also chmodx new scripts
│   ├── diff-envs.sh        # unified diff of changes between env-a and env-b
│   ├── compare-logs.sh     # side-by-side git log comparison
│   └── compare-tests.sh    # run a test command in both envs, diff the output
└── mise.toml               # new comparison tasks
```

These scripts complement (and share the `setup.sh` `chmod +x` step with) the agent
harness described in `ab-test-agent-harness.md`. Both specs target the same template
and should be implemented together or in sequence.

---

## Script Designs

### `scripts/diff-envs.sh`

Produces a unified diff of all changes made in `env-a` vs `env-b` for a given repo.
The diff is relative to the common ancestor of both branches — typically HEAD of the
repo at lab creation time.

```
Usage: scripts/diff-envs.sh [OPTIONS]

Options:
  -r, --repo <name>   Repo to diff (default: first repo, or all repos sequentially)
  -o, --output <path> Write diff to file instead of stdout
  -h, --help          Print this help and exit

Output: scratch/diff-<YYYYMMDD-HHMMSS>-<repo>.diff (or stdout if -o not given)
```

**Implementation:**
1. For the target repo, find:
   - `ENV_A_DIR` = `env-a/repos/<repo>`
   - `ENV_B_DIR` = `env-b/repos/<repo>`
   - `BRANCH_A` = current branch in env-a (from `git -C $ENV_A_DIR branch --show-current`)
   - `BRANCH_B` = current branch in env-b
   - `MERGE_BASE` = `git merge-base $BRANCH_A $BRANCH_B` (shared ancestor)
2. Generate three sections:
   ```
   == Changes in env-a (relative to merge-base) ==
   git diff $MERGE_BASE $BRANCH_A

   == Changes in env-b (relative to merge-base) ==
   git diff $MERGE_BASE $BRANCH_B

   == Difference between env-a and env-b ==
   git diff $BRANCH_A $BRANCH_B
   ```
3. Write to `scratch/diff-<ts>-<repo>.diff` and print the path

> **Note:** Because both branches were created from the same HEAD at lab creation time,
> `merge-base` will reliably be that creation-time HEAD commit.

---

### `scripts/compare-logs.sh`

Produces a readable side-by-side commit log for both environments, making it easy to
see the sequence of changes each agent made.

```
Usage: scripts/compare-logs.sh [OPTIONS]

Options:
  -r, --repo <name>   Repo to compare (default: all repos)
  -n, --count <n>     Number of commits to show per env (default: 20)
  -h, --help          Print this help and exit

Output: scratch/logs-<YYYYMMDD-HHMMSS>-<repo>.txt
```

**Output format:**
```
=== <lab-name> — <repo> — Commit Log Comparison ===
Generated: <timestamp>

--- env-a: repolab/<lab>/a/<repo> ---
abc1234 2026-02-28  Add JWT validation middleware
def5678 2026-02-28  Wire middleware into router

--- env-b: repolab/<lab>/b/<repo> ---
ghi9012 2026-02-28  Implement session-based auth
jkl3456 2026-02-28  Add session store configuration
mno7890 2026-02-28  Add logout endpoint
```

Git command per env:
```bash
git -C "$ENV_DIR" log --oneline --no-merges \
    --format="%h %as  %s" "$MERGE_BASE..HEAD"
```

---

### `scripts/compare-tests.sh`

Runs an arbitrary test command inside each environment's repo directory, captures
stdout/stderr, and writes a unified diff of the two outputs.

```
Usage: scripts/compare-tests.sh [OPTIONS] -- TEST_COMMAND

Options:
  -r, --repo <name>   Repo to test (required)
  -h, --help          Print this help and exit

Examples:
  scripts/compare-tests.sh --repo my-svc -- go test ./...
  scripts/compare-tests.sh --repo api -- npm test
  scripts/compare-tests.sh --repo app -- pytest -q

Output:
  scratch/tests-<ts>-<repo>-a.txt    (env-a raw output)
  scratch/tests-<ts>-<repo>-b.txt    (env-b raw output)
  scratch/tests-<ts>-<repo>.diff     (diff of the two outputs)
```

**Implementation:**
1. Run `TEST_COMMAND` in `env-a/repos/<repo>` and `env-b/repos/<repo>` in parallel
2. Capture stdout+stderr from each to separate temp files
3. On completion: copy to `scratch/`, generate diff, print summary:
   ```
   env-a exit: 0  (23 tests passed)
   env-b exit: 0  (25 tests passed)
   diff: scratch/tests-<ts>-<repo>.diff
   ```

---

## `mise.toml` Additions

```toml
# ---------------------------------------------------------------------------
# Comparison tasks — run after agents have made changes in both environments
# ---------------------------------------------------------------------------

[tasks.diff-envs]
description = "Unified diff of env-a vs env-b for a repo (set REPO=<name>)"
run = "scripts/diff-envs.sh --repo $REPO"

[tasks.compare-logs]
description = "Side-by-side git log of env-a and env-b (set REPO=<name>)"
run = "scripts/compare-logs.sh --repo $REPO"

[tasks.compare-tests]
description = "Run tests in both envs and diff results (set REPO=<name> TEST_CMD=<cmd>)"
run = "scripts/compare-tests.sh --repo $REPO -- $TEST_CMD"

[tasks.compare-all]
description = "Run diff-envs and compare-logs for all repos"
run = """
{{- range (index .Environments 0).Repos}}
scripts/diff-envs.sh --repo {{.Name}}
scripts/compare-logs.sh --repo {{.Name}}
{{end -}}
"""
```

> **Template note:** `compare-all` uses `{{range}}` so it is rendered with the actual
> repo list at lab creation time, producing a flat shell script with no runtime YAML
> parsing required.

---

## Output Conventions

All output files land in `scratch/` and follow this naming pattern:

| Script | Output file(s) |
|--------|----------------|
| `diff-envs.sh` | `scratch/diff-<ts>-<repo>.diff` |
| `compare-logs.sh` | `scratch/logs-<ts>-<repo>.txt` |
| `compare-tests.sh` | `scratch/tests-<ts>-<repo>-{a,b}.txt`, `scratch/tests-<ts>-<repo>.diff` |

The `<ts>` token is `YYYYMMDD-HHMMSS` from the local system clock at script invocation.
All output files are written with `0o644` permissions (readable, not executable).

---

## Workflow Diagram

```mermaid
flowchart TD
    A[Agents run in env-a and env-b\nvia run-agents.sh] --> B{What changed?}
    B --> C[diff-envs.sh\nCode diff between A and B]
    B --> D[compare-logs.sh\nCommit history comparison]
    B --> E[compare-tests.sh\nTest output comparison]
    C --> F[scratch/diff-*.diff]
    D --> G[scratch/logs-*.txt]
    E --> H[scratch/tests-*.diff\nscratch/tests-*-a.txt\nscratch/tests-*-b.txt]
    F --> I{Pick a winner}
    G --> I
    H --> I
    I --> J[Agentic summary\nsee ab-test-agentic-summary.md]
    I --> K[Manual review\ngit merge the winning branch]
```

---

## Implementation Notes

- All scripts share the same `setup.sh` `chmod +x` mechanism from the harness spec.
  If implementing both specs, `setup.sh` only needs to appear once.
- `diff-envs.sh` relies on `git merge-base`. Both branches must share a common ancestor
  (guaranteed by how `repolab lab create` creates them from the same HEAD). If the repo
  has no commits since lab creation, the diff will be empty — which is valid output.
- `compare-tests.sh` is intentionally generic: it accepts any shell command, so it
  works with any language's test runner. Users should set `TEST_CMD` appropriately for
  their stack.
- Scripts should work without any external dependencies beyond `git`, `bash`, and
  `diff` — all available on macOS and Linux by default.

## Out of Scope

- Automated merge / cherry-pick of the winning branch
- Visual / HTML diff output (plain text diffs only in this iteration)
- Performance benchmarking (test command output comparison only, not timing)
- Integration with CI systems
