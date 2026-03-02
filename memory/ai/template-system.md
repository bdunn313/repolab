# repolab — Template System

## Template Discovery Pipeline

```mermaid
flowchart LR
    A["List(userTemplatesDir)"] --> B["listEmbedded()\ngo:embed templates/*"]
    A --> C["listUserDir()\nfs.ReadDir on disk"]
    B --> D["[]*Template"]
    C --> D
    D --> E["FindByName(name)"]
    E --> F{"Meta.Extends set?"}
    F -->|yes| G["findBase() → t.Base = base"]
    F -->|no| H["Return Template"]
    G --> H
```

## Template Directory Layout

```
<template-name>/
├── .repolab.tpl.yml     ← Meta (never copied to lab)
├── AGENTS.md            ← Rendered via text/template
├── mise.toml            ← Rendered via text/template
├── scripts/             ← Rendered scripts
│   └── post_init.sh     ← Copied verbatim (exec bit preserved)
└── <dir>/.gitkeep       ← Creates empty dir (not rendered)
```

## Meta Fields (`.repolab.tpl.yml`)

```yaml
name: multi-repo          # required, unique identifier
description: "..."        # shown in template list
worktree_dir: repos       # subdirectory for single-env worktrees
post_init: scripts/setup.sh  # optional: runs once after lab creation
extends: multi-repo       # optional: inherit base template files
environments:             # optional: multi-env (A/B) mode
  - name: env-a
    worktree_dir: env-a/repos
  - name: env-b
    worktree_dir: env-b/repos
```

## Template Variables (`Vars`)

```mermaid
classDiagram
    class Vars {
        +string LabName
        +string Date
        +[]RepoVar Repos
        +[]EnvVar Environments
    }
    class RepoVar {
        +string Name
        +string Path
        +string WorktreePath
        +string Branch
    }
    class EnvVar {
        +string Name
        +[]RepoVar Repos
    }
    Vars --> RepoVar : single-env mode
    Vars --> EnvVar : multi-env (A/B) mode
    EnvVar --> RepoVar
```

## Template Rendering Rules

| File type | How rendered |
|---|---|
| `.repolab.tpl.yml` | Skipped — metadata only |
| `.gitkeep` | Creates empty directory, file not written |
| `post_init` script | Copied verbatim with `0755` (no template parsing) |
| Everything else | Passed through `text/template` with `Vars` |

## Inheritance (Extends)

- Child overlay is applied **after** base — child files win.
- Chained inheritance (base extending another base) is **not supported** (hard error).
- `FindByName` resolves the base; `List` does not populate `Base`.

## Built-in Templates

| Name | Description | Mode |
|---|---|---|
| `multi-repo` | Standard multi-repo lab with mise analysis tasks | Single-env |
| `ab-test` | A/B environment harness with comparison + summary scripts | Multi-env |

`ab-test` extends `multi-repo` (inherits AGENTS.md skeleton, overlays A/B structure).
