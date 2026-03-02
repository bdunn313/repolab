# repolab — Lab Lifecycle & State

## Lab State Model

```mermaid
classDiagram
    class State {
        +string Name
        +time.Time CreatedAt
        +string Template
        +string WorktreeDir
        +[]RepoState Repos
    }
    class RepoState {
        +string Name
        +string Path
        +string WorktreePath   ← relative to lab dir
        +string Branch
        +string Environment    ← empty for single-env
    }
    State --> RepoState : 1..*
```

**File location:** `<lab-dir>/.repolab.yml` (YAML, human-readable)

## Branch Naming Conventions

| Mode | Pattern | Example |
|---|---|---|
| Single-env | `repolab/<lab>/<repo>` | `repolab/auth-fix/api` |
| Multi-env (A/B) | `repolab/<lab>/<env>/<repo>` | `repolab/auth-fix/env-a/api` |

## Create Flow

```mermaid
flowchart TD
    Start["lab.Create(CreateOptions)"] --> CheckDir{"lab dir\nalready exists?"}
    CheckDir -->|yes| Fail1["error: already exists"]
    CheckDir -->|no| MkDir["os.MkdirAll(labDir)"]
    MkDir --> Mode{"Template has\nEnvironments?"}

    Mode -->|Multi-env A/B| EnvLoop["for each env × repo:\n  igit.AddWorktree()\n  track RepoState{Environment:env}"]
    Mode -->|Single-env| RepoLoop["for each repo:\n  igit.AddWorktree()\n  track RepoState{}"]

    EnvLoop --> Render["itemplate.Render()\n  Base files first, then child overlay\n  .gitkeep → empty dirs\n  post_init → verbatim copy"]
    RepoLoop --> Render

    Render --> WriteState["WriteState(.repolab.yml)"]
    WriteState --> PostInit{"post_init\nscript present?"}
    PostInit -->|yes| RunScript["runPostInit(script)\n  env: REPOLAB_LAB_NAME, REPOLAB_LAB_DIR\n  non-zero exit → warning, not abort"]
    PostInit -->|no| Hooks
    RunScript --> Hooks["hooks.Run(post-create, labDir)"]
    Hooks --> Return["return labDir, nil"]
```

## Teardown Flow (with Safety Checks)

```mermaid
flowchart TD
    Start["lab.Teardown(TeardownOptions)"] --> ReadState["ReadState(.repolab.yml)"]
    ReadState --> PreHook["hooks.Run(pre-teardown)"]
    PreHook --> Force{"--force\nflag?"}

    Force -->|no| SafetyCheck["CheckTeardownSafety()\nfor each repo:"]
    SafetyCheck --> WorktreeCheck["igit.CheckWorktree():\n  - UncommittedFiles (git status --porcelain)\n  - NoUpstream (no remote tracking)\n  - UnmergedCommits (branch..origin/main)\n  - OutOfDateCommits (branch..branch@{upstream})"]
    WorktreeCheck --> Dirty{"any dirty\nworktrees?"}
    Dirty -->|yes| ErrUnsafe["return ErrUnsafeWorktrees{Statuses}"]
    Dirty -->|no| Remove

    Force -->|yes| Remove["for each repo:\n  igit.RemoveWorktree()\n  igit.DeleteBranch()"]
    Remove --> RmDir["os.RemoveAll(labDir)"]
    RmDir --> PostHook["hooks.Run(post-teardown)"]
```

## Add/Remove Repo Flow

```mermaid
flowchart LR
    AddRepo["lab.AddRepo()\n1. ReadState\n2. Derive worktreeDir\n3. igit.AddWorktree()\n4. Append RepoState\n5. WriteState\n6. hooks post-add-repo"]

    RemoveRepo["lab.RemoveRepo()\n1. ReadState\n2. Safety check (unless --force)\n3. igit.RemoveWorktree()\n4. igit.DeleteBranch()\n5. Filter remaining repos\n6. WriteState\n7. hooks post-remove-repo"]
```

## Hooks System

Hook scripts are resolved in priority order:

1. `<lab-dir>/.repolab/hooks/<event>`
2. `~/.config/repolab/hooks/<event>`

**Events:** `post-create`, `pre-teardown`, `post-teardown`, `post-add-repo`, `post-remove-repo`

Hook env vars: `REPOLAB_LAB_DIR`, `REPOLAB_EVENT`, `REPOLAB_LAB_NAME`
Non-zero exit → warning to stderr, never blocks the operation.
