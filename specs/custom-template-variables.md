# Custom Template Variables

**Status:** Complete (March 6, 2026)

## Problem

Templates currently have a fixed set of variables (`LabName`, `Date`, `Repos`, `Environments`).
A user creating a custom template cannot define additional variables — for example, a project
name, a Jira ticket ID, a model provider, or any other domain-specific value. The only way to
inject custom data is to edit rendered files after lab creation.

## Goal

Allow templates to declare custom variables in `.repolab.tpl.yml`. The `lab create` wizard
automatically prompts for each custom variable, and the values are available in template files
alongside the built-in variables.

## Design

### Meta extension

Add a `variables` list to `.repolab.tpl.yml`:

```yaml
name: my-template
description: "Template with custom vars"
worktree_dir: "repos"

variables:
  - name: ProjectName
    description: "Human-readable project name"
    # type defaults to "string" (free-text input)

  - name: TicketID
    description: "Issue tracker ticket"
    default: ""

  - name: Model
    description: "LLM model to use"
    type: select
    options:
      - claude-sonnet-4-20250514
      - claude-opus-4-20250514
      - o3
    default: claude-sonnet-4-20250514
```

#### Variable spec fields

| Field         | Required | Description                                          |
|---------------|----------|------------------------------------------------------|
| `name`        | yes      | Template variable name (PascalCase, used in `{{.Custom.Name}}`) |
| `description` | yes      | Shown as the input label/help text in the wizard     |
| `type`        | no       | `string` (default) or `select`                       |
| `options`     | no       | Required when `type: select`; list of allowed values |
| `default`     | no       | Pre-filled default; empty string if omitted          |

Only `string` and `select` types are supported initially. This covers free-text input and
pick-from-a-list, which handle the vast majority of use cases without complex validation.

### Template access

Custom variables are available under a `.Custom` map in templates:

```markdown
# {{.Custom.ProjectName}}

Model: {{.Custom.Model}}
Ticket: {{.Custom.TicketID}}
```

Using a `.Custom` namespace keeps custom variables cleanly separated from built-in ones,
avoids name collisions, and requires no changes to the existing `Vars` struct fields.

### Vars struct change

```go
type Vars struct {
    LabName      string
    Date         string
    Repos        []RepoVar
    Environments []EnvVar
    Custom       map[string]string  // new
}
```

### Meta struct change

```go
type VarSpec struct {
    Name        string   `yaml:"name"`
    Description string   `yaml:"description"`
    Type        string   `yaml:"type,omitempty"`     // "string" (default) or "select"
    Options     []string `yaml:"options,omitempty"`   // for type: select
    Default     string   `yaml:"default,omitempty"`
}

// In Meta:
Variables []VarSpec `yaml:"variables,omitempty"`
```

### Wizard integration (`cmd/lab/create.go`)

After collecting lab name, repos, and template — but before the preview — the wizard
iterates `selectedTpl.Meta.Variables` and builds huh form fields:

- `type: string` (or empty) -> `huh.NewInput().Title(v.Description).Value(&val)`
- `type: select` -> `huh.NewSelect().Title(v.Description).Options(...).Value(&val)`

Default values are pre-filled. The collected values populate `Custom` on the `Vars` passed
to both the preview render and the actual `Create` call.

For non-interactive mode (`--yes`), defaults are used. Variables without defaults produce
an error in `--yes` mode (the user must provide them via flags or accept that defaults apply).

### CLI flag for custom vars

Add a repeatable `--var` flag to `lab create`:

```
repolab lab create mylab --template my-template --var ProjectName=Foo --var Model=o3
```

`--var` values override wizard prompts and defaults. Combined with `--yes`, this enables
fully non-interactive lab creation with custom templates.

### State preservation

Custom variable values are stored in `.repolab.yml` so they're available for future
operations (e.g., re-rendering, inspection):

```yaml
name: my-lab
template: my-template
custom_vars:
  ProjectName: "Foo"
  Model: "o3"
  TicketID: ""
```

Add to the `State` struct:

```go
CustomVars map[string]string `yaml:"custom_vars,omitempty"`
```

### Validation

At template load time (`readMeta`):
- Each variable must have a non-empty `name` and `description`
- Names must be valid Go identifiers (used in templates)
- `select` type must have at least one option
- If `default` is set on a `select`, it must be one of the options
- Duplicate variable names are rejected

### Inherited templates

When a child template extends a base, variables are merged:
- Child variables override base variables with the same name
- Base-only variables are still prompted
- Order: base variables first, then child-only variables

This mirrors the file overlay behavior already used for template inheritance.

## Scope

### In scope
- `VarSpec` type and `Variables` field on `Meta`
- `Custom` field on `Vars`
- Wizard prompts for custom variables (huh input + select)
- `--var` CLI flag
- Validation at meta parse time
- Variable merging for inherited templates
- State persistence of custom var values
- Tests for meta parsing, validation, rendering with custom vars, and variable merging

### Out of scope
- Complex types (bool, int, list, nested objects) — can be added later
- Conditional file inclusion based on variable values
- Variable-driven directory structure changes
- Refactoring built-in variables (LabName, Date) into the same system — the built-in
  variables are structurally different (computed from lab state, not user input) and
  forcing them through the same mechanism would add complexity without clear benefit

## Implementation order

1. **Meta + validation**: Add `VarSpec`, `Variables` to `Meta`, validate in `readMeta`
2. **Vars + rendering**: Add `Custom` to `Vars`, wire through `NewVars` / `Render`
3. **Wizard**: Prompt for custom vars in `cmd/lab/create.go`, add `--var` flag
4. **State**: Persist `CustomVars` in `.repolab.yml`
5. **Inheritance**: Merge variables from base + child templates
6. **Tests**: Meta parsing, validation, render with custom vars, merge behavior

## Example: full custom template

```
my-template/
  .repolab.tpl.yml
  AGENTS.md
  SPEC.md
```

`.repolab.tpl.yml`:
```yaml
name: my-template
description: "Project kickoff template"
worktree_dir: "repos"
variables:
  - name: ProjectName
    description: "Project name"
  - name: Objective
    description: "What are we trying to accomplish?"
  - name: Model
    description: "Preferred LLM"
    type: select
    options: [claude-sonnet-4-20250514, claude-opus-4-20250514]
    default: claude-sonnet-4-20250514
```

`AGENTS.md`:
```markdown
# {{.Custom.ProjectName}}

Created: {{.Date}}
Model: {{.Custom.Model}}

## Objective

{{.Custom.Objective}}

## Repos
{{range .Repos}}
- **{{.Name}}**: `./{{.WorktreePath}}`
{{- end}}
```

## Completion Summary

Implemented custom template variables across the full stack:

- **Meta + Validation** (`internal/template/`): Added `VarSpec` type with `Name`, `Description`,
  `Type` (string/select), `Options`, and `Default` fields. Added `Variables []VarSpec` to `Meta`.
  Validation in `readMeta` enforces: non-empty name/description, valid Go identifiers, no
  duplicate names, valid type (string or select), select requires options, select default must
  be one of the options.

- **Vars + Rendering** (`internal/template/template.go`): Added `Custom map[string]string` to
  `Vars`. Custom vars are accessible in templates as `{{.Custom.KeyName}}`. No changes needed
  to rendering — `text/template` handles map access natively.

- **Wizard + CLI** (`cmd/lab/create.go`): Added `--var key=value` repeatable flag. After
  template selection, iterates `Meta.Variables` building huh input/select fields for variables
  not provided via `--var`. In `--yes` mode, defaults are used without prompting. Flag values
  and wizard responses are merged into `Custom` on the preview vars and `CreateOptions`.

- **State Persistence** (`internal/lab/state.go`): Added `CustomVars map[string]string` to
  `State` (yaml: `custom_vars,omitempty`). Values are written during `Create` and round-trip
  through YAML correctly.

- **Inheritance Merge** (`internal/template/template.go`): `MergeVariables(base, child)` merges
  variable specs: base vars first (overridden by child when same name), then child-only vars
  appended. Used in `collectCustomVars` when `tpl.Base` is set.

- **Tests**: 14 new tests covering meta parsing with variables, all 6 validation error cases,
  rendering with custom vars (both `Render` and `RenderFileToString`), merge behavior
  (override, empty base, empty child), and state round-trip with/without custom vars.
