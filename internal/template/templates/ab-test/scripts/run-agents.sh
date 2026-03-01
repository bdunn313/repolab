#!/usr/bin/env bash
# scripts/run-agents.sh — A/B environment agentic harness.
# Rendered at lab creation: lab name and repo list are embedded as constants.
#
# Usage: scripts/run-agents.sh [OPTIONS] -- PROMPT
#
# Options:
#   -a, --agent <name>    Agent to use: claude (default), codex, gemini
#   -r, --repo  <name>    Target repo inside each env (headless default: all repos
#                         run sequentially; tmux default: first repo)
#   -t, --tmux            Start agents in a new tmux session (headed mode)
#   -s, --session <name>  tmux session name (default: repolab-<lab-name>)
#   -h, --help            Print this help and exit
#
# Environment variables:
#   REPOLAB_AGENT   Overrides --agent flag
set -euo pipefail

# ── Lab constants (rendered by Go text/template at lab creation) ──────────
LAB_NAME="{{.LabName}}"
REPOS=({{range (index .Environments 0).Repos}}"{{.Name}}" {{end}})

# ── Defaults ──────────────────────────────────────────────────────────────
AGENT="${REPOLAB_AGENT:-claude}"
REPO=""
TMUX_MODE=false
SESSION_NAME="repolab-${LAB_NAME}"
PROMPT=""

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
LAB_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

# ── Usage ─────────────────────────────────────────────────────────────────
usage() {
  cat <<EOF
Usage: scripts/run-agents.sh [OPTIONS] -- PROMPT

Options:
  -a, --agent <name>    Agent to use: claude (default), codex, gemini
  -r, --repo  <name>    Target repo inside each env (headless default: all repos)
  -t, --tmux            Start agents in a new tmux session (headed mode)
  -s, --session <name>  tmux session name (default: repolab-<lab-name>)
  -h, --help            Print this help and exit

Environment variables:
  REPOLAB_AGENT         Overrides --agent flag

Examples:
  # Headless: run all repos in both envs in background, log output to scratch/
  scripts/run-agents.sh -- "Refactor the auth module to use JWT"

  # Headless with a specific agent and repo
  scripts/run-agents.sh --agent gemini --repo my-service -- "Add unit tests"

  # Tmux: open two windows and start claude interactively in each
  scripts/run-agents.sh --tmux -- "Implement the retry logic"
EOF
}

# ── Argument parsing ───────────────────────────────────────────────────────
while [[ $# -gt 0 ]]; do
  case "$1" in
    -a|--agent)   AGENT="$2";        shift 2 ;;
    -r|--repo)    REPO="$2";         shift 2 ;;
    -t|--tmux)    TMUX_MODE=true;    shift   ;;
    -s|--session) SESSION_NAME="$2"; shift 2 ;;
    -h|--help)    usage; exit 0              ;;
    --)           shift; PROMPT="$*"; break  ;;
    *)            echo "error: unknown option: $1" >&2; usage; exit 1 ;;
  esac
done

# ── Resolve target repo ────────────────────────────────────────────────────
# Headless mode: --repo is optional; omitting it runs all repos sequentially
# within each env's background subshell (see run_headless below).
# Tmux mode: interactive sessions target one repo at a time, so we default
# to the first repo when --repo is not given.
if [[ "$TMUX_MODE" == true && -z "$REPO" ]]; then
  REPO="${REPOS[0]:-}"
fi

if [[ "$TMUX_MODE" == true && -z "$REPO" ]]; then
  echo "error: no repo found in lab" >&2
  exit 1
fi

# ── Validate agent binary ──────────────────────────────────────────────────
if ! command -v "$AGENT" &>/dev/null; then
  echo "error: agent '$AGENT' not found on PATH" >&2
  echo "Install it or choose another agent with --agent (claude, codex, gemini)" >&2
  exit 1
fi

# ── Headless mode ──────────────────────────────────────────────────────────
run_headless() {
  local ts
  ts="$(date '+%Y%m%d-%H%M%S')"
  local log_a="${LAB_DIR}/scratch/run-${ts}-a.log"
  local log_b="${LAB_DIR}/scratch/run-${ts}-b.log"

  # Build agent command as an array for safe argument handling
  local -a cmd_args
  case "$AGENT" in
    claude)  cmd_args=(claude --print "$PROMPT") ;;
    codex)   cmd_args=(codex "$PROMPT") ;;
    gemini)  cmd_args=(gemini -p "$PROMPT") ;;
    *)       cmd_args=("$AGENT" "$PROMPT") ;;
  esac

  # Determine which repos to run. If --repo was given, target only that repo;
  # otherwise iterate all repos sequentially within each env's subshell.
  local -a target_repos
  if [[ -n "$REPO" ]]; then
    target_repos=("$REPO")
  else
    target_repos=("${REPOS[@]}")
  fi

  echo "Starting ${AGENT} in env-a → scratch/run-${ts}-a.log"
  (
    for repo in "${target_repos[@]}"; do
      repo_dir="${LAB_DIR}/env-a/repos/${repo}"
      if [[ ! -d "$repo_dir" ]]; then
        echo "warning: directory not found, skipping: $repo_dir" >&2
        continue
      fi
      (cd "$repo_dir" && "${cmd_args[@]}") >> "$log_a" 2>&1
    done
  ) &
  local pid_a=$!

  echo "Starting ${AGENT} in env-b → scratch/run-${ts}-b.log"
  (
    for repo in "${target_repos[@]}"; do
      repo_dir="${LAB_DIR}/env-b/repos/${repo}"
      if [[ ! -d "$repo_dir" ]]; then
        echo "warning: directory not found, skipping: $repo_dir" >&2
        continue
      fi
      (cd "$repo_dir" && "${cmd_args[@]}") >> "$log_b" 2>&1
    done
  ) &
  local pid_b=$!

  # Wait for both, capturing exit codes independently
  local exit_a=0 exit_b=0
  wait "$pid_a" || exit_a=$?
  wait "$pid_b" || exit_b=$?

  echo ""
  printf "%-8s  %-42s  %s\n" "env"   "log"                          "exit"
  printf "%-8s  %-42s  %d\n" "env-a" "scratch/run-${ts}-a.log"      "$exit_a"
  printf "%-8s  %-42s  %d\n" "env-b" "scratch/run-${ts}-b.log"      "$exit_b"
}

# ── Tmux mode ──────────────────────────────────────────────────────────────
run_tmux() {
  if ! command -v tmux &>/dev/null; then
    echo "error: tmux is not installed or not on PATH" >&2
    echo "Install tmux or omit --tmux to use headless mode" >&2
    exit 1
  fi

  local env_a_dir="${LAB_DIR}/env-a/repos/${REPO}"
  local env_b_dir="${LAB_DIR}/env-b/repos/${REPO}"

  # Attach to existing session rather than recreating it
  if tmux has-session -t "$SESSION_NAME" 2>/dev/null; then
    echo "Attaching to existing tmux session: $SESSION_NAME"
    if [[ -n "${TMUX:-}" ]]; then
      exec tmux switch-client -t "$SESSION_NAME"
    else
      exec tmux attach-session -t "$SESSION_NAME"
    fi
  fi

  # Choose the headed (interactive) command for this agent
  local headed_cmd
  case "$AGENT" in
    claude)  headed_cmd="claude" ;;
    codex)   headed_cmd="codex" ;;
    gemini)  headed_cmd="gemini" ;;
    *)       headed_cmd="$AGENT" ;;
  esac

  # Create detached session; first window covers env-a
  tmux new-session -d -s "$SESSION_NAME" -n "env-a"
  tmux send-keys -t "${SESSION_NAME}:env-a" "cd '${env_a_dir}' && ${headed_cmd}" Enter

  # Second window for env-b
  tmux new-window -t "$SESSION_NAME" -n "env-b"
  tmux send-keys -t "${SESSION_NAME}:env-b" "cd '${env_b_dir}' && ${headed_cmd}" Enter

  # Return focus to env-a
  tmux select-window -t "${SESSION_NAME}:env-a"

  echo "tmux session '${SESSION_NAME}' created"
  echo "  [env-a] ${AGENT} in env-a/repos/${REPO}"
  echo "  [env-b] ${AGENT} in env-b/repos/${REPO}"

  if [[ -n "${TMUX:-}" ]]; then
    exec tmux switch-client -t "$SESSION_NAME"
  else
    exec tmux attach-session -t "$SESSION_NAME"
  fi
}

# ── Main ───────────────────────────────────────────────────────────────────
if [[ "$TMUX_MODE" == true ]]; then
  run_tmux
else
  if [[ -z "$PROMPT" ]]; then
    echo "error: a prompt is required in headless mode (use -- PROMPT)" >&2
    usage
    exit 1
  fi
  run_headless
fi
