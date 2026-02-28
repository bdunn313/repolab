#!/usr/bin/env bash
# scripts/compare-tests.sh — Run a test command in both A/B environments and diff the output.
# Rendered at lab creation: lab name and repo list are embedded as constants.
#
# Usage: scripts/compare-tests.sh [OPTIONS] -- TEST_COMMAND
#
# Options:
#   -r, --repo <name>  Repo to test (default: first repo)
#   -h, --help         Print this help and exit
#
# Examples:
#   scripts/compare-tests.sh --repo my-svc -- go test ./...
#   scripts/compare-tests.sh --repo api    -- npm test
#   scripts/compare-tests.sh --repo app    -- pytest -q
set -euo pipefail

# ── Lab constants (rendered by Go text/template at lab creation) ──────────
LAB_NAME="{{.LabName}}"
REPOS=({{range (index .Environments 0).Repos}}"{{.Name}}" {{end}})

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
LAB_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

REPO=""
TEST_CMD=()

usage() {
  cat <<EOF
Usage: scripts/compare-tests.sh [OPTIONS] -- TEST_COMMAND

Options:
  -r, --repo <name>  Repo to test (default: first repo)
  -h, --help         Print this help and exit

Examples:
  scripts/compare-tests.sh --repo my-svc -- go test ./...
  scripts/compare-tests.sh --repo api    -- npm test
  scripts/compare-tests.sh --repo app    -- pytest -q

Output:
  scratch/tests-<ts>-<repo>-a.txt   (env-a output)
  scratch/tests-<ts>-<repo>-b.txt   (env-b output)
  scratch/tests-<ts>-<repo>.diff    (diff of the two outputs)
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -r|--repo) REPO="$2"; shift 2 ;;
    -h|--help) usage; exit 0      ;;
    --) shift; TEST_CMD=("$@"); break ;;
    *) echo "error: unknown option: $1" >&2; usage; exit 1 ;;
  esac
done

if [[ -z "$REPO" ]]; then
  REPO="${REPOS[0]:-}"
fi

if [[ -z "$REPO" ]]; then
  echo "error: no repo found in lab; use --repo <name>" >&2
  usage
  exit 1
fi

if [[ ${#TEST_CMD[@]} -eq 0 ]]; then
  echo "error: a test command is required (use -- TEST_COMMAND)" >&2
  usage
  exit 1
fi

env_a_dir="${LAB_DIR}/env-a/repos/${REPO}"
env_b_dir="${LAB_DIR}/env-b/repos/${REPO}"

for dir in "$env_a_dir" "$env_b_dir"; do
  if [[ ! -d "$dir" ]]; then
    echo "error: directory not found: $dir" >&2
    exit 1
  fi
done

ts="$(date '+%Y%m%d-%H%M%S')"
mkdir -p "${LAB_DIR}/scratch"

out_a="${LAB_DIR}/scratch/tests-${ts}-${REPO}-a.txt"
out_b="${LAB_DIR}/scratch/tests-${ts}-${REPO}-b.txt"
out_diff="${LAB_DIR}/scratch/tests-${ts}-${REPO}.diff"

echo "Running in env-a: ${TEST_CMD[*]}"
(cd "$env_a_dir" && "${TEST_CMD[@]}" >"$out_a" 2>&1) &
pid_a=$!

echo "Running in env-b: ${TEST_CMD[*]}"
(cd "$env_b_dir" && "${TEST_CMD[@]}" >"$out_b" 2>&1) &
pid_b=$!

exit_a=0
exit_b=0
wait "$pid_a" || exit_a=$?
wait "$pid_b" || exit_b=$?

# Generate diff of the two outputs (diff exits non-zero when files differ — that's ok)
diff "$out_a" "$out_b" > "$out_diff" || true

echo ""
printf "%-8s  %-6s  %s\n" "env" "exit" "output"
printf "%-8s  %-6d  %s\n" "env-a" "$exit_a" "$out_a"
printf "%-8s  %-6d  %s\n" "env-b" "$exit_b" "$out_b"
echo ""
echo "diff: ${out_diff}"
