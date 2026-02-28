#!/usr/bin/env bash
# scripts/compare-logs.sh — Side-by-side commit log comparison for both A/B environments.
# Rendered at lab creation: lab name and repo list are embedded as constants.
#
# Usage: scripts/compare-logs.sh [OPTIONS]
#
# Options:
#   -r, --repo <name>  Repo to compare (default: all repos sequentially)
#   -n, --count <n>    Number of commits to show per env (default: 20)
#   -h, --help         Print this help and exit
set -euo pipefail

# ── Lab constants (rendered by Go text/template at lab creation) ──────────
LAB_NAME="{{.LabName}}"
REPOS=({{range (index .Environments 0).Repos}}"{{.Name}}" {{end}})

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
LAB_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

REPO=""
COUNT=20

usage() {
  cat <<EOF
Usage: scripts/compare-logs.sh [OPTIONS]

Options:
  -r, --repo <name>  Repo to compare (default: all repos sequentially)
  -n, --count <n>    Number of commits to show per env (default: 20)
  -h, --help         Print this help and exit

Output: scratch/logs-<YYYYMMDD-HHMMSS>-<repo>.txt
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -r|--repo)  REPO="$2";  shift 2 ;;
    -n|--count) COUNT="$2"; shift 2 ;;
    -h|--help)  usage; exit 0       ;;
    *) echo "error: unknown option: $1" >&2; usage; exit 1 ;;
  esac
done

log_repo() {
  local repo="$1"
  local ts
  ts="$(date '+%Y%m%d-%H%M%S')"
  local env_a_dir="${LAB_DIR}/env-a/repos/${repo}"
  local env_b_dir="${LAB_DIR}/env-b/repos/${repo}"

  for dir in "$env_a_dir" "$env_b_dir"; do
    if [[ ! -d "$dir" ]]; then
      echo "error: directory not found: $dir" >&2
      return 1
    fi
  done

  local branch_a branch_b merge_base
  branch_a="$(git -C "$env_a_dir" branch --show-current)"
  branch_b="$(git -C "$env_b_dir" branch --show-current)"
  merge_base="$(git -C "$env_a_dir" merge-base "$branch_a" "$branch_b")"

  local out_path="${LAB_DIR}/scratch/logs-${ts}-${repo}.txt"
  mkdir -p "${LAB_DIR}/scratch"

  {
    echo "=== ${LAB_NAME} — ${repo} — Commit Log Comparison ==="
    echo "Generated: $(date -u '+%Y-%m-%dT%H:%M:%SZ')"
    echo ""
    echo "--- env-a: ${branch_a} ---"
    git -C "$env_a_dir" log --oneline --no-merges \
        --format="%h %as  %s" --max-count="$COUNT" "${merge_base}..HEAD" \
        || echo "(no commits)"
    echo ""
    echo "--- env-b: ${branch_b} ---"
    git -C "$env_b_dir" log --oneline --no-merges \
        --format="%h %as  %s" --max-count="$COUNT" "${merge_base}..HEAD" \
        || echo "(no commits)"
  } > "$out_path"

  echo "log written to: ${out_path}"
}

target_repos=()
if [[ -n "$REPO" ]]; then
  target_repos=("$REPO")
else
  target_repos=("${REPOS[@]}")
fi

if [[ ${#target_repos[@]} -eq 0 ]]; then
  echo "error: no repos found in lab" >&2
  exit 1
fi

for r in "${target_repos[@]}"; do
  log_repo "$r"
done
