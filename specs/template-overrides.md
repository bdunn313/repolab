# Template Overrides and Default Templates Directory

**Status:** Implemented

### Summary

Defaulted `templates_dir` to `~/.config/repolab/templates/` in config, changed `List()` to
deduplicate so user templates override embedded templates with the same name (user-first
ordering), added `templates_dir` to the init wizard, and updated `template list` to show
`[user, overrides built-in]` for override templates. Added `EmbeddedNames()` helper. Four
new tests cover: user override dedup, user-first ordering, embedded names, and FindByName
preferring user templates.

## Problem

Three gaps prevent users from easily customizing the built-in templates:

1. **No default templates directory.** `templates_dir` defaults to `""`, so template discovery only finds embedded templates until the user explicitly configures a path. The `template new` command has to prompt for a directory on first use rather than having a sensible default.

2. **User templates can't override built-in templates.** `List()` returns embedded templates first, then user templates. `findInList()` returns the first match. So if a user creates a template named `multi-repo` in their templates dir, the embedded one still wins. There's no way to customize a built-in template in-place — only to create one with a different name.

3. **`init` doesn't configure `templates_dir`.** The init wizard only asks for `labs_dir` and repos. Users have to discover `templates_dir` exists by reading docs or hitting the `template new` prompt.

## Changes

### 1. Default `templates_dir` to `~/.config/repolab/templates/`

In `internal/config/config.go`, change the default from `""` to `"~/.config/repolab/templates"`:

```go
v.SetDefault("templates_dir", filepath.Join(home, ".config", "repolab", "templates"))
```

The directory doesn't need to exist — `listUserDir` already returns `nil, nil` for non-existent directories. This just means template discovery always checks the user dir, and `template new` has a destination without prompting.

### 2. User templates override embedded templates with the same name

Change `List()` so that when a user template has the same `name` as an embedded template, the user template wins. Two approaches:

**Option A — reverse the append order (user first, embedded second) and keep first-match-wins in `findInList`.**

This is the simplest change but alters the display order in `template list`.

**Option B — keep embedded-first ordering but deduplicate: skip embedded templates whose name matches a user template.**

```go
func List(userTemplatesDir string) ([]*Template, error) {
    embedded, err := listEmbedded()
    if err != nil {
        return nil, err
    }

    var user []*Template
    if userTemplatesDir != "" {
        user, err = listUserDir(userTemplatesDir)
        if err != nil {
            return nil, err
        }
    }

    // Build set of user template names for dedup
    userNames := make(map[string]bool, len(user))
    for _, t := range user {
        userNames[t.Meta.Name] = true
    }

    var result []*Template
    // User templates first (they override built-ins)
    result = append(result, user...)
    // Embedded templates, skipping any overridden by user
    for _, t := range embedded {
        if !userNames[t.Meta.Name] {
            result = append(result, t)
        }
    }
    return result, nil
}
```

**Recommendation: Option B.** It's explicit about the override semantics, puts user templates first in listings (showing customizations prominently), and doesn't change `findInList`.

The `template list` output should also indicate overrides:

```
NAME         DESCRIPTION
multi-repo   Multi-repo analysis lab [user, overrides built-in]
ab-test      A/B comparison lab [built-in]
my-custom    My custom template [user]
```

### 3. Add `templates_dir` to the `init` wizard

Add a step to the init form after labs_dir:

```go
huh.NewInput().
    Title("Templates directory").
    Description("Where custom templates are stored").
    Value(&templatesDir),
```

Pre-populated with the default (`~/.config/repolab/templates`). User can accept or change it.

### 4. `template new --base` already works correctly

`template new --base` calls `FindByName(name, cfg.TemplatesDir)` which searches all available templates. With changes #1 and #2, this now correctly finds both embedded and user templates, and user overrides take precedence. No changes needed to `template new`.

After this spec is implemented, the workflow for overriding a built-in template is:

```bash
# Scaffold from the built-in, giving it the SAME name
repolab template new multi-repo --base multi-repo

# Edit the scaffolded files
$EDITOR ~/.config/repolab/templates/multi-repo/AGENTS.md

# Now all future labs using "multi-repo" use your version
repolab lab create my-lab
```

## Out of scope

- Template versioning or diffing against the built-in original
- Auto-migration when built-in templates are updated upstream
- Template composition / layering (separate spec)
