# run-agents.sh — Multi-Repo Default Behavior

## Status
**TODO**

## Overview

`scripts/run-agents.sh` in the `ab-test` template currently defaults to the **first repo
only** when `--repo` is not specified:

```bash
if [[ -z "$REPO" ]]; then
  REPO="${REPOS[0]:-}"
fi
```

The original spec says:

> Default (`--repo` not given): iterate all repos and run the agent in each repo
> directory sequentially within each environment's background process.

Labs with multiple repos silently skip all but the first. Fix the script to match the
stated behavior.

## What Needs to Change

**`internal/template/templates/ab-test/scripts/run-agents.sh`**

In headless mode, when `--repo` is not given, loop over `"${REPOS[@]}"` inside each
environment's background subshell:

```bash
# headless, no --repo: iterate all repos sequentially within each env's subshell
run_env() {
  local env_dir="$1" log="$2"
  for repo in "${REPOS[@]}"; do
    local repo_dir="${env_dir}/${repo}"
    if [[ -d "$repo_dir" ]]; then
      (cd "$repo_dir" && "${cmd_args[@]}") >> "$log" 2>&1
    fi
  done
}

(run_env "${LAB_DIR}/env-a/repos" "$log_a") &
pid_a=$!
(run_env "${LAB_DIR}/env-b/repos" "$log_b") &
pid_b=$!
```

When `--repo` is given, target only that repo (current behavior is correct).

In tmux mode the behavior is unchanged — tmux windows `cd` to a single repo directory.
If `--repo` is not given in tmux mode, default to the first repo (interactive sessions
typically target one repo at a time). Add a comment explaining the distinction.

Also remove the early directory-existence validation (lines 90-98 in the current script)
for the no-`--repo` case — it checks a single directory that may not exist for all repos.
Instead, validate inside the loop and skip missing repos with a warning to stderr.

## Tests

Add one test to `internal/template/template_test.go`:

**`TestAbTestTemplate_RunAgentsMultiRepoVars`** — render with two repos (`frontend`,
`backend`) and assert both appear in the rendered `REPOS` array in `run-agents.sh`.
(The `TestAbTestTemplate_MultiRepoVarsRendered` test already covers this; this spec
can reuse that coverage and does not require a separate new test if the existing test
already exercises `run-agents.sh` with two repos — which it does.)

So no new test is strictly needed; the fix is purely in the shell script template.
Verify by re-running the existing `TestAbTestTemplate_MultiRepoVarsRendered` test
after the change.

## Out of Scope

- Parallel multi-repo runs within a single env (sequential is correct per original spec)
- Tmux multi-repo window creation (one window per env is sufficient for interactive use)
