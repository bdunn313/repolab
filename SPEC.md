# Repolab Spec (Human Written)

We are creating a new tool called `repolab` from scratch. The overall goal of the tool is to provide an easy way
to spin up and perform multi-repo work with code assistant tools like Claude Code by setting up different ephemeral environments
and tools with existing patterns like git workspaces.

## High level user experience

Users are able to generate a clean "lab" for one or more repos based on a configurable base template. The lab allows for isolated environments for agents to work in and perform meta analysis on without creating ephemeral artifacts directly on a repo branch. Users can add/remove repos easily from the lab, and can wrap up and shut down work. Configurable hooks of some sort for CRUD actions should exist so that users can write custom scripts like leveraging a headless claude code to analyze the end result of a lab before tearing it down.


## Multi-repo analysis

User should be able to select 1 or more git repos from a list to include on the new lab folder being set up. The script should be able to automatically create matching git worktrees for each repo and be ready to use when creating a lab based on a template. Lab templates should dictate where repos should be worktree'd to. The base usecase is just targeting a base folder of `repos/` relative to the lab's directory, but more advance use cases could be imagined like setting up A/B test environments by creating 2 worktrees for each repo, etc.

## Environments are template-driven

The end result of environments should be template-driven for the user. Go template conventions should be used for templating; we do not need to re-invent the wheel.

Available templates should be dictated by a config directory with a `templates/` directory and folders for each indvidual 'mode'. Everything in the folder should be copied wholesale. A preview of the template's `AGENTS.md` file can be shown to aid in template selection.

Variables can be included in templates to change some behavior. For example, some basic context of the repos included in a multi-repo analysis situation could be included automatically in a top-level `AGENTS.md` file so that agents can learn how to find relevant repositories without having to start by reading through each repo before beginning a task.


### Example: Multi-repo lab template

In this example template, labs are a wrapper around one or more repos, with a top-level folder to house some meta files and agent guides. This top level directory serves as a playground and ephemeral space for assistants and agents to create temporary files or for templated extra tools to be added to a workstream. The goal is to create isolated workstreams primarily with git workspaces.

```
lab-a
├── AGENTS.md
├── SPEC.md
├── analysis
└── repos
    ├── repo-a
    └── repo-b
    
```

`lab-a` is the name given for the new lab folder. Labs should be created in a base directory which is configurable. `repos` house one or more repos. `analysis` is a generic folder where agents are coached to store generated docs or analysis artifacts. Additional folders like `tools` or `mcp` could also be included potentially

## Cross-repository analysis

Providing some sensible tools out of the box for cross-repository analysis of code would be worthwhile. For a first version, some basic per-repo code complexity analysis, and cross-repo analysis could be valuable. The `code-maat` project and `Your code as a Crime Scene` book have some great tools and techniques that might be viable for a few useful tools.

Tooling should be provided using `mise` and `mise tasks` in any templated tooling created. If tooling is truly generic and doesn't need to be used on a per-lab basis, adding them to the CLI tool could make sense, but generally the idea is for `repolab` to be more about managing the environments than as a coordinated tool that is used during the work.


