#!/usr/bin/env bash
# cross-deps.sh — Cross-repo dependency graph from package manifests.
# Supports: go.mod, package.json, Cargo.toml, requirements.txt, pyproject.toml,
#           pom.xml, build.gradle
# Output: analysis/cross-repo-deps.json
set -euo pipefail

REPOS_DIR="repos"
OUTPUT="analysis/cross-repo-deps.json"

mkdir -p analysis

# --- Build a map of module identifiers per repo ---
# Each repo can have multiple identifiers (module path, package name, etc.)
# Format: repo_name<TAB>identifier<TAB>ecosystem
tmpidents=$(mktemp)
tmpedges=$(mktemp)
trap 'rm -f "$tmpidents" "$tmpedges"' EXIT

for repo_dir in "$REPOS_DIR"/*/; do
    [ -d "$repo_dir" ] || continue
    repo_name=$(basename "$repo_dir")

    # Go: go.mod → module path
    if [ -f "$repo_dir/go.mod" ]; then
        mod=$(awk '/^module / { print $2; exit }' "$repo_dir/go.mod")
        [ -n "$mod" ] && echo -e "${repo_name}\t${mod}\tgo" >> "$tmpidents"
    fi

    # Node: package.json → name
    if [ -f "$repo_dir/package.json" ]; then
        pkg_name=$(grep -m1 '"name"' "$repo_dir/package.json" 2>/dev/null | sed 's/.*"name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/' || true)
        [ -n "$pkg_name" ] && echo -e "${repo_name}\t${pkg_name}\tnode" >> "$tmpidents"
    fi

    # Rust: Cargo.toml → package name
    if [ -f "$repo_dir/Cargo.toml" ]; then
        crate_name=$(awk '/^\[package\]/{found=1} found && /^name[[:space:]]*=/{gsub(/[" ]/, "", $3); print $3; exit}' "$repo_dir/Cargo.toml" || true)
        [ -n "$crate_name" ] && echo -e "${repo_name}\t${crate_name}\trust" >> "$tmpidents"
    fi

    # Python: pyproject.toml → project name
    if [ -f "$repo_dir/pyproject.toml" ]; then
        py_name=$(awk '/^\[project\]/{found=1} found && /^name[[:space:]]*=/{gsub(/[" ]/, "", $3); print $3; exit}' "$repo_dir/pyproject.toml" || true)
        [ -n "$py_name" ] && echo -e "${repo_name}\t${py_name}\tpython" >> "$tmpidents"
    fi

    # Python: setup.py / setup.cfg → package name (best-effort)
    if [ -f "$repo_dir/setup.py" ]; then
        py_name=$(grep -m1 'name=' "$repo_dir/setup.py" 2>/dev/null | sed "s/.*name=['\"]\\([^'\"]*\\)['\"].*/\\1/" || true)
        [ -n "$py_name" ] && echo -e "${repo_name}\t${py_name}\tpython" >> "$tmpidents"
    fi

    # Java: pom.xml → groupId:artifactId
    if [ -f "$repo_dir/pom.xml" ]; then
        group=$(sed -n '/<parent>/,/<\/parent>/!{ s/.*<groupId>\(.*\)<\/groupId>.*/\1/p; }' "$repo_dir/pom.xml" | head -1 || true)
        artifact=$(sed -n '/<parent>/,/<\/parent>/!{ s/.*<artifactId>\(.*\)<\/artifactId>.*/\1/p; }' "$repo_dir/pom.xml" | head -1 || true)
        if [ -n "$group" ] && [ -n "$artifact" ]; then
            echo -e "${repo_name}\t${group}:${artifact}\tjava" >> "$tmpidents"
            echo -e "${repo_name}\t${group}\tjava" >> "$tmpidents"
        fi
    fi
done

if [ ! -s "$tmpidents" ]; then
    echo '{"repos":{},"edges":[],"note":"no recognized package manifests found"}' > "$OUTPUT"
    echo "cross-deps: no package manifests found"
    exit 0
fi

# --- For each repo, check manifests for references to other repos ---
while IFS=$'\t' read -r src_repo src_ident src_eco; do
    # For each other repo's identifier, check if src_repo's manifests reference it
    while IFS=$'\t' read -r tgt_repo tgt_ident tgt_eco; do
        [ "$src_repo" = "$tgt_repo" ] && continue

        found=0
        repo_dir="$REPOS_DIR/$src_repo"

        case "$tgt_eco" in
            go)
                if [ -f "$repo_dir/go.mod" ]; then
                    grep -q "$tgt_ident" "$repo_dir/go.mod" 2>/dev/null && found=1
                fi
                # Also check .go files for imports
                if [ $found -eq 0 ]; then
                    grep -rq --include='*.go' "\"$tgt_ident" "$repo_dir/" 2>/dev/null && found=1
                fi
                ;;
            node)
                if [ -f "$repo_dir/package.json" ]; then
                    grep -q "\"$tgt_ident\"" "$repo_dir/package.json" 2>/dev/null && found=1
                fi
                ;;
            rust)
                if [ -f "$repo_dir/Cargo.toml" ]; then
                    grep -q "$tgt_ident" "$repo_dir/Cargo.toml" 2>/dev/null && found=1
                fi
                ;;
            python)
                for manifest in "$repo_dir/requirements.txt" "$repo_dir/pyproject.toml" "$repo_dir/setup.py" "$repo_dir/setup.cfg"; do
                    if [ -f "$manifest" ]; then
                        grep -qi "$tgt_ident" "$manifest" 2>/dev/null && { found=1; break; }
                    fi
                done
                ;;
            java)
                if [ -f "$repo_dir/pom.xml" ]; then
                    grep -q "$tgt_ident" "$repo_dir/pom.xml" 2>/dev/null && found=1
                fi
                if [ $found -eq 0 ] && [ -f "$repo_dir/build.gradle" ]; then
                    grep -q "$tgt_ident" "$repo_dir/build.gradle" 2>/dev/null && found=1
                fi
                ;;
        esac

        if [ $found -eq 1 ]; then
            echo -e "${src_repo}\t${tgt_repo}\t${tgt_ident}\t${tgt_eco}" >> "$tmpedges"
        fi
    done < "$tmpidents"
done < "$tmpidents"

# --- Build JSON output using awk to avoid subshell variable issues ---
{
    # Repos section
    sort -t$'\t' -k1,1 "$tmpidents" | awk -F'\t' '
    BEGIN { print "{"; print "  \"repos\": {" }
    {
        if ($1 != prev) {
            if (prev != "") print "]},"
            printf "    \"%s\": {\"identifiers\": [\"%s\"", $1, $2
            prev = $1
        } else {
            printf ", \"%s\"", $2
        }
    }
    END {
        if (prev != "") print "]}"
        print "  },"
    }'

    # Edges section
    echo '  "edges": ['
    if [ -s "$tmpedges" ]; then
        sort -u "$tmpedges" | awk -F'\t' '
        NR > 1 { print "," }
        { printf "    {\"from\": \"%s\", \"to\": \"%s\", \"via\": \"%s\", \"ecosystem\": \"%s\"}", $1, $2, $3, $4 }
        END { if (NR > 0) print "" }'
    fi
    echo "  ]"
    echo "}"
} > "$OUTPUT"

edge_count=0
[ -s "$tmpedges" ] && edge_count=$(sort -u "$tmpedges" | wc -l | tr -d ' ')
echo "cross-deps: wrote $OUTPUT ($edge_count dependency edges)"
