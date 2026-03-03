#!/usr/bin/env bash
# hotspots.sh — Change frequency × complexity (LOC) hotspot analysis.
# Uses git log for revision counts and cloc/wc for LOC.
# Output: analysis/hotspots.csv
set -euo pipefail

REPOS_DIR="repos"
OUTPUT="analysis/hotspots.csv"

mkdir -p analysis

has_cloc() { command -v cloc &>/dev/null; }

tmprevs=$(mktemp)
tmploc=$(mktemp)
trap 'rm -f "$tmprevs" "$tmploc"' EXIT

for repo_dir in "$REPOS_DIR"/*/; do
    [ -d "$repo_dir" ] || continue
    repo_name=$(basename "$repo_dir")

    # --- Change frequency: commits per file ---
    git -C "$repo_dir" log --format=format: --name-only --no-renames 2>/dev/null | \
        grep -v '^$' | sort | uniq -c | sort -rn | \
        while read -r count filepath; do
            echo -e "${repo_name}\t${filepath}\t${count}"
        done >> "$tmprevs"

    # --- LOC per file ---
    if has_cloc; then
        cloc --by-file --csv --quiet "$repo_dir" 2>/dev/null | \
            tail -n +2 | grep -v '^$' | \
            while IFS=, read -r lang fname blank comment code; do
                # cloc CSV: language,filename,blank,comment,code
                # Strip the repo_dir prefix to get relative path
                rel="${fname#"$repo_dir"}"
                [ -n "$code" ] && [[ "$code" =~ ^[0-9]+$ ]] && echo -e "${repo_name}\t${rel}\t${code}"
            done >> "$tmploc"
    else
        # Fallback: wc -l for all non-binary files
        find "$repo_dir" -type f -not -path '*/.git/*' -not -path '*/vendor/*' \
            -not -path '*/node_modules/*' -not -path '*/.build/*' | while read -r f; do
            lines=$(wc -l < "$f" 2>/dev/null | tr -d ' ' || echo "0")
            rel="${f#"$repo_dir"}"
            [ "$lines" -gt 0 ] 2>/dev/null && echo -e "${repo_name}\t${rel}\t${lines}"
        done >> "$tmploc"
    fi
done

# --- Join on repo+filename, compute hotspot score ---
{
    echo "repo,file,revisions,loc,score"

    # Build associative lookup from LOC file, then join with revisions
    awk -F'\t' '
    NR == FNR {
        key = $1 "\t" $2
        loc[key] = $3
        next
    }
    {
        key = $1 "\t" $2
        if (key in loc) {
            score = $3 * loc[key]
            printf "%s,%s,%s,%s,%d\n", $1, $2, $3, loc[key], score
        }
    }
    ' "$tmploc" "$tmprevs" | sort -t, -k5 -rn
} > "$OUTPUT"

total=$(tail -n +2 "$OUTPUT" | wc -l | tr -d ' ')
echo "hotspots: wrote $OUTPUT ($total files ranked by revision × LOC)"
