# Language-Agnostic Static Analysis for Multi-Repo Template

**Status:** Implemented

## Philosophy

Simple proxies — change frequency, LOC, file co-change, dependency manifests — reveal
architectural truths without needing to parse any language. The best analysis tools
(code-maat, cloc) work across languages by operating on git history and file metrics
rather than language ASTs.

## What Changed

Replaced 5 Go-specific scripts (`cross-imports`, `interfaces`, `registrations`,
`type-xrefs`, `concrete-refs`) with 5 language-agnostic scripts that use git, grep,
cloc, and dependency manifests.

### Scripts

| Script | Output | What it does |
|--------|--------|-------------|
| `overview.sh` | `analysis/repo-overview.txt` | Per-repo directory tree, file counts by extension, LOC by language |
| `cross-deps.sh` | `analysis/cross-repo-deps.json` | Dependency graph from manifests (go.mod, package.json, Cargo.toml, etc.) |
| `hotspots.sh` | `analysis/hotspots.csv` | Change frequency × LOC — the code-maat hotspot approach |
| `coupling.sh` | `analysis/coupling.csv` | Temporal coupling — files that change together across repos |
| `cross-refs.sh` | `analysis/cross-repo-refs.csv` | Grep-based cross-repo references by module path / package name |

### Supported Ecosystems (cross-deps + cross-refs)

- Go (`go.mod`)
- Node (`package.json`)
- Rust (`Cargo.toml`)
- Python (`pyproject.toml`, `requirements.txt`, `setup.py`)
- Java (`pom.xml`, `build.gradle`)

### Prerequisites

- Required: `bash`, `grep`, `awk`, `sed`, `git`
- Optional: `cloc` (for LOC breakdowns; falls back to `wc -l`), `tree` (for directory structure)
- No language-specific toolchains required
