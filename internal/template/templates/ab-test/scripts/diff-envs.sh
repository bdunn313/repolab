#!/usr/bin/env bash
# scripts/diff-envs.sh — Unified diff of changes in env-a vs env-b for a repo.
# Rendered at lab creation: lab name and repo list are embedded as constants.
#
# Usage: scripts/diff-envs.sh [OPTIONS]
#
# Options:
#   -r, --repo <name>   Repo to diff (default: all repos sequentially)
#   -o, --output <path> Write output to file instead of auto-named scratch file
#   -h, --help          Print this help and exit
set -euo pipefail

# ── Lab constants (rendered by Go text/template at lab creation) ──────────
LAB_NAME="{{.LabName}}"
REPOS=({{range (index .Environments 0).Repos}}"{{.Name}}" {{end}})

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
LAB_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

REPO=""
OUTPUT_PATH=""

usage() {
  cat <<EOF
Usage: scripts/diff-envs.sh [OPTIONS]

Options:
  -r, --repo <name>   Repo to diff (default: all repos sequentially)
  -o, --output <path> Write output to file instead of auto-named scratch file
  -h, --help          Print this help and exit

Output: scratch/diff-<YYYYMMDD-HHMMSS>-<repo>.diff
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -r|--repo)   REPO="$2";        shift 2 ;;
    -o|--output) OUTPUT_PATH="$2"; shift 2 ;;
    -h|--help)   usage; exit 0             ;;
    *) echo "error: unknown option: $1" >&2; usage; exit 1 ;;
  esac
done

diff_repo() {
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

  local out_path="${OUTPUT_PATH:-${LAB_DIR}/scratch/diff-${ts}-${repo}.diff}"
  mkdir -p "$(dirname "$out_path")"

  {
    echo "=== ${LAB_NAME} — ${repo} — Env Diff ==="
    echo "Generated: $(date -u '+%Y-%m-%dT%H:%M:%SZ')"
    echo "Merge base: ${merge_base}"
    echo ""
    echo "== Changes in env-a (${branch_a} relative to merge-base) =="
    git -C "$env_a_dir" diff "${merge_base}" "${branch_a}" || true
    echo ""
    echo "== Changes in env-b (${branch_b} relative to merge-base) =="
    git -C "$env_b_dir" diff "${merge_base}" "${branch_b}" || true
    echo ""
    echo "== Difference between env-a and env-b =="
    git -C "$env_a_dir" diff "${branch_a}" "${branch_b}" || true
  } > "$out_path"

  echo "diff written to: ${out_path}"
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
  diff_repo "$r"
done
