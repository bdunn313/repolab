#!/usr/bin/env bash
# overview.sh — Per-repo structure overview: tree, file counts, LOC by language.
# Output: analysis/repo-overview.txt
set -euo pipefail

REPOS_DIR="repos"
OUTPUT="analysis/repo-overview.txt"

mkdir -p analysis

has_cloc() { command -v cloc &>/dev/null; }

{
    for repo_dir in "$REPOS_DIR"/*/; do
        [ -d "$repo_dir" ] || continue
        repo_name=$(basename "$repo_dir")

        echo "================================================================================"
        echo "REPO: $repo_name"
        echo "================================================================================"
        echo ""

        # --- Directory tree (depth-limited) ---
        echo "## Directory Structure (depth 3)"
        echo ""
        if command -v tree &>/dev/null; then
            tree -d -L 3 --noreport "$repo_dir" 2>/dev/null || find "$repo_dir" -maxdepth 3 -type d | sed "s|^$repo_dir||" | sort
        else
            find "$repo_dir" -maxdepth 3 -type d | sed "s|^$repo_dir||" | sort
        fi
        echo ""

        # --- File count by extension ---
        echo "## File Counts by Extension (top 20)"
        echo ""
        find "$repo_dir" -type f -not -path '*/.git/*' -not -path '*/vendor/*' -not -path '*/node_modules/*' | \
            sed 's/.*\.//' | sort | uniq -c | sort -rn | head -20
        echo ""

        # --- LOC by language ---
        echo "## Lines of Code"
        echo ""
        if has_cloc; then
            cloc --quiet --hide-rate "$repo_dir" 2>/dev/null || echo "(cloc failed — skipping)"
        else
            echo "(cloc not installed — falling back to wc -l)"
            echo ""
            find "$repo_dir" -type f -not -path '*/.git/*' -not -path '*/vendor/*' -not -path '*/node_modules/*' \
                \( -name '*.go' -o -name '*.js' -o -name '*.ts' -o -name '*.py' -o -name '*.rs' \
                   -o -name '*.java' -o -name '*.rb' -o -name '*.c' -o -name '*.cpp' -o -name '*.h' \
                   -o -name '*.css' -o -name '*.html' -o -name '*.yaml' -o -name '*.yml' -o -name '*.toml' \
                   -o -name '*.json' -o -name '*.sh' -o -name '*.md' \) \
                -exec wc -l {} + 2>/dev/null | tail -1 || echo "0 total"
        fi
        echo ""

        # --- Top-level contents ---
        echo "## Top-Level Files and Directories"
        echo ""
        ls -1F "$repo_dir" | head -40
        echo ""
        echo ""
    done
} > "$OUTPUT"

repo_count=$(find "$REPOS_DIR" -maxdepth 1 -mindepth 1 -type d | wc -l | tr -d ' ')
echo "overview: wrote $OUTPUT ($repo_count repos)"
