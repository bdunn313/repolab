#!/usr/bin/env bash
# coupling.sh — Temporal coupling: files that change together in the same commits.
# Uses git log to find co-changing files across repo boundaries.
# Output: analysis/coupling.csv
set -euo pipefail

REPOS_DIR="repos"
OUTPUT="analysis/coupling.csv"
MIN_COCHANGES="${MIN_COCHANGES:-3}"  # minimum co-changes to report

mkdir -p analysis

tmpcommits=$(mktemp)
tmppairs=$(mktemp)
tmpfilecounts=$(mktemp)
trap 'rm -f "$tmpcommits" "$tmppairs" "$tmpfilecounts"' EXIT

# --- Collect per-commit file lists with repo prefix ---
for repo_dir in "$REPOS_DIR"/*/; do
    [ -d "$repo_dir" ] || continue
    repo_name=$(basename "$repo_dir")

    # Each commit becomes: COMMIT_SEP then repo/file lines
    git -C "$repo_dir" log --format=format:"COMMIT_SEP" --name-only --no-renames 2>/dev/null | \
        awk -v repo="$repo_name" '
        /^COMMIT_SEP$/ { print; next }
        /^$/ { next }
        { print repo "/" $0 }
        ' >> "$tmpcommits"
done

# --- Count total changes per file ---
grep -v '^COMMIT_SEP$' "$tmpcommits" | grep -v '^$' | sort | uniq -c | \
    awk '{ print $2 "\t" $1 }' > "$tmpfilecounts"

# --- Find co-changing file pairs ---
# Process commit groups: for each commit, emit all pairs of files
awk '
/^COMMIT_SEP$/ {
    # Process previous commit group
    for (i = 1; i < n; i++) {
        for (j = i + 1; j <= n; j++) {
            # Ensure consistent ordering
            if (files[i] < files[j])
                print files[i] "\t" files[j]
            else
                print files[j] "\t" files[i]
        }
    }
    n = 0
    next
}
/^$/ { next }
{
    n++
    files[n] = $0
}
END {
    # Process last commit group
    for (i = 1; i < n; i++) {
        for (j = i + 1; j <= n; j++) {
            if (files[i] < files[j])
                print files[i] "\t" files[j]
            else
                print files[j] "\t" files[i]
        }
    }
}
' "$tmpcommits" | sort | uniq -c | sort -rn | \
    awk -v min="$MIN_COCHANGES" '$1 >= min { print $2 "\t" $3 "\t" $1 }' > "$tmppairs"

# --- Build CSV with coupling percentage ---
{
    echo "file_a,file_b,co_changes,total_changes_a,total_changes_b,coupling_pct"

    while IFS=$'\t' read -r file_a file_b cochanges; do
        total_a=$(awk -F'\t' -v f="$file_a" '$1 == f { print $2; exit }' "$tmpfilecounts")
        total_b=$(awk -F'\t' -v f="$file_b" '$1 == f { print $2; exit }' "$tmpfilecounts")
        total_a="${total_a:-0}"
        total_b="${total_b:-0}"

        # Coupling % = co_changes / max(total_a, total_b) * 100
        if [ "$total_a" -gt 0 ] && [ "$total_b" -gt 0 ]; then
            max=$total_a
            [ "$total_b" -gt "$max" ] && max=$total_b
            pct=$(awk "BEGIN { printf \"%.1f\", ($cochanges / $max) * 100 }")
        else
            pct="0.0"
        fi

        echo "$file_a,$file_b,$cochanges,$total_a,$total_b,$pct"
    done < "$tmppairs"
} > "$OUTPUT"

pair_count=$(tail -n +2 "$OUTPUT" | wc -l | tr -d ' ')
echo "coupling: wrote $OUTPUT ($pair_count file pairs with >= $MIN_COCHANGES co-changes)"
