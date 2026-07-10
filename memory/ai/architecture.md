# repolab — Package Architecture

## Package Dependency Graph

```mermaid
graph TD
    main["main.go"] --> cmd_root["cmd/root.go"]

    cmd_root --> cmd_lab["cmd/\ncreate · list · teardown\nadd-repo · remove-repo · repos\n(top-level, not nested under lab)"]
    cmd_root --> cmd_template["cmd/template/\nlist · preview · new"]
    cmd_root --> cmd_config["cmd/config/\nshow · set\nrepo add/list/remove"]
    cmd_root --> cmd_init["cmd/init.go\n(huh TUI wizard)"]

    cmd_lab --> ilab["internal/lab\nCreate · List · Teardown\nAddRepo · RemoveRepo\nCheckTeardownSafety"]
    cmd_lab --> itemplate["internal/template\nList · FindByName · Render\nRenderFileToString · Scaffold"]
    cmd_lab --> igit["internal/git\nAddWorktree · RemoveWorktree\nDeleteBranch · BranchName\nCheckWorktree"]
    cmd_lab --> iconfig["internal/config\nLoad · Save · AddRepo · RemoveRepo"]

    cmd_template --> itemplate
    cmd_config --> iconfig

    ilab --> igit
    ilab --> itemplate
    ilab --> iconfig
    ilab --> ihooks["internal/hooks\nRun(event, labPath)"]

    ihooks --> iconfig

    itemplate --> embed["go:embed\ntemplates/*"]
```

## Layering Rules

| Layer | Role | Rule |
|---|---|---|
| `cmd/` | CLI surface | Thin orchestration: TUI (huh), flags, output formatting only. **No business logic.** |
| `internal/lab` | Core lifecycle | Create / List / Teardown / AddRepo / RemoveRepo. Owns `.repolab.yml`. |
| `internal/template` | Template engine | fs.FS discovery (embedded + user dir), `text/template` rendering, inheritance |
| `internal/git` | Git operations | Exec-based only (no library). Worktree add/remove/branch, safety status checks |
| `internal/config` | Config persistence | Viper-backed TOML at `~/.config/repolab/config.toml` |
| `internal/hooks` | Lifecycle events | Lab-local hooks first, then global config dir hooks |

## Key Data Flow: Lab Creation

```mermaid
sequenceDiagram
    participant CLI as cmd/create
    participant Tpl as internal/template
    participant Lab as internal/lab
    participant Git as internal/git
    participant FS as Filesystem

    CLI->>Tpl: List() — discover templates
    CLI->>CLI: huh TUI (name, repos, template)
    CLI->>Tpl: RenderFileToString(AGENTS.md) — preview
    CLI->>Lab: Create(CreateOptions)
    Lab->>Git: AddWorktree(repoPath, worktreePath, branch)
    Lab->>Tpl: Render(template, labDir, vars)
    Tpl->>FS: Walk+render each file via text/template
    Lab->>FS: WriteState(.repolab.yml)
    Lab->>Lab: runPostInit(script)
    Lab->>Hooks: Run(post-create, labDir)
```
