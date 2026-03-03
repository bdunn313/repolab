#!/usr/bin/env bash
# cross-refs.sh — Grep-based cross-repo references.
# Finds where one repo references another by module path, package name, or repo name.
# Output: analysis/cross-repo-refs.csv
set -euo pipefail

REPOS_DIR="repos"
OUTPUT="analysis/cross-repo-refs.csv"

mkdir -p analysis

# --- Build identifiers per repo ---
# Each repo gets: module paths from manifests + the repo directory name itself
tmpidents=$(mktemp)
tmpresults=$(mktemp)
trap 'rm -f "$tmpidents" "$tmpresults"' EXIT

for repo_dir in "$REPOS_DIR"/*/; do
    [ -d "$repo_dir" ] || continue
    repo_name=$(basename "$repo_dir")

    # Always include the repo directory name as an identifier
    echo -e "${repo_name}\t${repo_name}" >> "$tmpidents"

    # Go: module path
    if [ -f "$repo_dir/go.mod" ]; then
        mod=$(awk '/^module / { print $2; exit }' "$repo_dir/go.mod")
        [ -n "$mod" ] && echo -e "${repo_name}\t${mod}" >> "$tmpidents"
    fi

    # Node: package name
    if [ -f "$repo_dir/package.json" ]; then
        pkg=$(grep -m1 '"name"' "$repo_dir/package.json" 2>/dev/null | sed 's/.*"name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/' || true)
        [ -n "$pkg" ] && echo -e "${repo_name}\t${pkg}" >> "$tmpidents"
    fi

    # Rust: crate name
    if [ -f "$repo_dir/Cargo.toml" ]; then
        crate=$(awk '/^\[package\]/{found=1} found && /^name[[:space:]]*=/{gsub(/[" ]/, "", $3); print $3; exit}' "$repo_dir/Cargo.toml" || true)
        [ -n "$crate" ] && echo -e "${repo_name}\t${crate}" >> "$tmpidents"
    fi

    # Python: package name
    if [ -f "$repo_dir/pyproject.toml" ]; then
        pyname=$(awk '/^\[project\]/{found=1} found && /^name[[:space:]]*=/{gsub(/[" ]/, "", $3); print $3; exit}' "$repo_dir/pyproject.toml" || true)
        [ -n "$pyname" ] && echo -e "${repo_name}\t${pyname}" >> "$tmpidents"
    fi

    # Java: groupId
    if [ -f "$repo_dir/pom.xml" ]; then
        group=$(sed -n '/<parent>/,/<\/parent>/!{ s/.*<groupId>\(.*\)<\/groupId>.*/\1/p; }' "$repo_dir/pom.xml" | head -1 || true)
        [ -n "$group" ] && echo -e "${repo_name}\t${group}" >> "$tmpidents"
    fi
done

repo_count=$(find "$REPOS_DIR" -maxdepth 1 -mindepth 1 -type d 2>/dev/null | wc -l | tr -d ' ')
if [ "$repo_count" -lt 2 ]; then
    echo "source_repo,target_repo,source_file,line_number,match_context" > "$OUTPUT"
    echo "cross-refs: fewer than 2 repos — nothing to cross-reference"
    exit 0
fi

# --- Grep each repo for references to other repos' identifiers ---
for src_dir in "$REPOS_DIR"/*/; do
    [ -d "$src_dir" ] || continue
    src_repo=$(basename "$src_dir")

    while IFS=$'\t' read -r tgt_repo tgt_ident; do
        [ "$src_repo" = "$tgt_repo" ] && continue

        # Skip very short identifiers (too many false positives)
        [ "${#tgt_ident}" -lt 4 ] && continue

        # Grep for the identifier, excluding binary files and common noise dirs
        grep -rn --include='*.go' --include='*.js' --include='*.ts' --include='*.py' \
             --include='*.rs' --include='*.java' --include='*.rb' --include='*.c' \
             --include='*.cpp' --include='*.h' --include='*.yaml' --include='*.yml' \
             --include='*.toml' --include='*.json' --include='*.xml' --include='*.gradle' \
             --include='*.tf' --include='*.sh' --include='*.md' \
             -l "$tgt_ident" "$src_dir" 2>/dev/null | while read -r filepath; do
            # Get matching lines with context
            grep -n "$tgt_ident" "$filepath" 2>/dev/null | head -5 | while IFS=: read -r lineno context; do
                rel="${filepath#"$src_dir"}"
                # Truncate context to 120 chars and escape commas
                context=$(echo "$context" | sed 's/,/;/g' | cut -c1-120)
                echo "$src_repo,$tgt_repo,$rel,$lineno,$context" >> "$tmpresults"
            done
        done
    done < "$tmpidents"
done

# --- Build CSV ---
{
    echo "source_repo,target_repo,source_file,line_number,match_context"
    if [ -s "$tmpresults" ]; then
        sort -t, -k1,2 -k3,3 "$tmpresults" | uniq
    fi
} > "$OUTPUT"

ref_count=0
[ -s "$tmpresults" ] && ref_count=$(sort -u "$tmpresults" | wc -l | tr -d ' ')
echo "cross-refs: wrote $OUTPUT ($ref_count cross-repo references)"
