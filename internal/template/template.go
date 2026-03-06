// Package template handles discovery and rendering of repolab lab templates.
// Templates are directories containing a .repolab.tpl.yml metadata file and
// any files to copy into the lab, rendered via Go's text/template engine.
// Built-in templates are embedded in the binary via go:embed.
package template

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"gopkg.in/yaml.v3"
)

const metaFileName = ".repolab.tpl.yml"
const embeddedRoot = "templates"

// Warning describes a non-fatal issue encountered during template discovery,
// such as a malformed user template that was skipped.
type Warning struct {
	// TemplateName is the directory name of the problematic template.
	TemplateName string
	// Err is the underlying error that caused the template to be skipped.
	Err error
}

func (w Warning) Error() string {
	return fmt.Sprintf("skipping template %q: %s", w.TemplateName, w.Err)
}

// PrintWarnings writes any template discovery warnings to stderr.
func PrintWarnings(warnings []Warning) {
	for _, w := range warnings {
		fmt.Fprintf(os.Stderr, "warning: %s\n", w.Error())
	}
}

// VarSpec describes a custom variable declared in a template's .repolab.tpl.yml.
// Custom variables are prompted during lab creation and available in templates
// as {{.Custom.Name}}.
type VarSpec struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Type        string   `yaml:"type,omitempty"`    // "string" (default) or "select"
	Options     []string `yaml:"options,omitempty"`  // required when Type is "select"
	Default     string   `yaml:"default,omitempty"`
}

// EnvSpec describes one environment in a multi-environment (A/B) template.
// When a template declares Environments, a worktree is created for each repo
// in each environment, placed under that environment's WorktreeDir.
type EnvSpec struct {
	Name        string `yaml:"name"`
	WorktreeDir string `yaml:"worktree_dir"`
}

// Meta holds a template's metadata from .repolab.tpl.yml.
type Meta struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	WorktreeDir string `yaml:"worktree_dir"`
	// PostInit is retained only to detect legacy templates and emit a migration error.
	PostInit string `yaml:"post_init,omitempty"`
	// Extends is the name of a template to inherit from. Files from the base template
	// are rendered first; files in this template overlay (overwrite) the base files.
	Extends string `yaml:"extends,omitempty"`
	// Environments defines multiple isolated environments (e.g. A/B testing).
	// When set, WorktreeDir is ignored; each environment's WorktreeDir is used instead.
	Environments []EnvSpec `yaml:"environments,omitempty"`
	// Variables declares custom template variables prompted during lab creation.
	Variables []VarSpec `yaml:"variables,omitempty"`
}

// Template represents a discovered lab template.
type Template struct {
	Meta Meta
	// FS is the filesystem rooted at the template directory.
	FS fs.FS
	// Dir is the absolute path for user-defined templates (empty for embedded).
	Dir string
	// Base is the resolved base template when Meta.Extends is set.
	// It is populated by FindByName; templates returned by List do not have it set.
	Base *Template
}

// Vars are the template variables available in all template files.
type Vars struct {
	LabName string
	Date    string
	// Repos contains per-repo info in single-environment mode.
	// In multi-environment (A/B) mode this is nil; use Environments instead.
	Repos []RepoVar
	// Environments is populated when the template declares multiple environments.
	// Each entry contains the environment name and its per-repo worktree info.
	Environments []EnvVar
	// Custom holds user-provided values for template-declared custom variables.
	// Accessible in templates as {{.Custom.KeyName}}.
	Custom map[string]string
}

// RepoVar is the per-repo info available in templates.
type RepoVar struct {
	Name         string
	Path         string
	WorktreePath string
	Branch       string
}

// EnvVar is the per-environment info available in multi-environment templates.
type EnvVar struct {
	Name  string
	Repos []RepoVar
}

// NewVars builds template variables for a lab.
func NewVars(labName string, repos []RepoVar) Vars {
	return Vars{
		LabName: labName,
		Date:    time.Now().Format(time.RFC3339),
		Repos:   repos,
	}
}

// MergeVariables merges base and child variable specs for inherited templates.
// Child variables override base variables with the same name.
// Order: base variables first, then child-only variables appended.
func MergeVariables(base, child []VarSpec) []VarSpec {
	if len(base) == 0 {
		return child
	}
	if len(child) == 0 {
		return base
	}

	childByName := make(map[string]VarSpec, len(child))
	for _, v := range child {
		childByName[v.Name] = v
	}

	var merged []VarSpec
	usedChild := make(map[string]bool, len(child))

	// Base variables first, overridden by child if same name
	for _, bv := range base {
		if cv, ok := childByName[bv.Name]; ok {
			merged = append(merged, cv)
			usedChild[bv.Name] = true
		} else {
			merged = append(merged, bv)
		}
	}

	// Append child-only variables
	for _, cv := range child {
		if !usedChild[cv.Name] {
			merged = append(merged, cv)
		}
	}

	return merged
}

// List returns all available templates and any warnings from skipped user templates.
// User templates appear first and override embedded templates with the same name.
func List(userTemplatesDir string) ([]*Template, []Warning, error) {
	embedded, err := listEmbedded()
	if err != nil {
		return nil, nil, err
	}

	var user []*Template
	var warnings []Warning
	if userTemplatesDir != "" {
		user, warnings, err = listUserDir(userTemplatesDir)
		if err != nil {
			return nil, nil, err
		}
	}

	// Build set of user template names for dedup
	userNames := make(map[string]bool, len(user))
	for _, t := range user {
		userNames[t.Meta.Name] = true
	}

	// User templates first (they override built-ins)
	var result []*Template
	result = append(result, user...)
	// Embedded templates, skipping any overridden by user
	for _, t := range embedded {
		if !userNames[t.Meta.Name] {
			result = append(result, t)
		}
	}
	return result, warnings, nil
}

// EmbeddedNames returns the set of names of all embedded (built-in) templates.
func EmbeddedNames() (map[string]bool, error) {
	embedded, err := listEmbedded()
	if err != nil {
		return nil, err
	}
	names := make(map[string]bool, len(embedded))
	for _, t := range embedded {
		names[t.Meta.Name] = true
	}
	return names, nil
}

// FindByName returns the template with the given name, with inheritance resolved,
// along with any warnings from skipped user templates.
// If the template declares Extends, the base template is looked up and attached as Base.
// Chained inheritance (base also extending another template) is not supported.
func FindByName(name, userTemplatesDir string) (*Template, []Warning, error) {
	templates, warnings, err := List(userTemplatesDir)
	if err != nil {
		return nil, nil, err
	}
	t, err := findInList(name, templates)
	if err != nil {
		return nil, warnings, err
	}
	if t.Meta.Extends != "" {
		base, err := findBase(t.Meta.Extends, templates)
		if err != nil {
			return nil, warnings, fmt.Errorf("resolving base template for %q: %w", name, err)
		}
		t.Base = base
	}
	return t, warnings, nil
}

func findInList(name string, templates []*Template) (*Template, error) {
	for _, t := range templates {
		if t.Meta.Name == name {
			return t, nil
		}
	}
	return nil, fmt.Errorf("template %q not found", name)
}

func findBase(name string, templates []*Template) (*Template, error) {
	for _, t := range templates {
		if t.Meta.Name == name {
			if t.Meta.Extends != "" {
				return nil, fmt.Errorf("chained inheritance is not supported: base template %q also extends %q", name, t.Meta.Extends)
			}
			return t, nil
		}
	}
	return nil, fmt.Errorf("base template %q not found", name)
}

// ReadAgentsMD returns the rendered AGENTS.md content (as raw bytes, no template rendering).
// If the child template does not have AGENTS.md and has a Base, the base is consulted.
func ReadAgentsMD(t *Template) (string, error) {
	data, err := fs.ReadFile(t.FS, "AGENTS.md")
	if err != nil {
		if t.Base != nil {
			return ReadAgentsMD(t.Base)
		}
		return "", fmt.Errorf("reading AGENTS.md: %w", err)
	}
	return string(data), nil
}

// RenderFileToString renders a single template file with the given vars and returns the result
// as a string. Returns an empty string (no error) if the file does not exist in the template.
// If the file is not found in the child template and t.Base is set, the base is consulted.
func RenderFileToString(t *Template, fileName string, vars Vars) (string, error) {
	src, err := fs.ReadFile(t.FS, fileName)
	if err != nil {
		if os.IsNotExist(err) {
			if t.Base != nil {
				return RenderFileToString(t.Base, fileName, vars)
			}
			return "", nil
		}
		return "", fmt.Errorf("reading %s: %w", fileName, err)
	}
	tmpl, err := template.New(fileName).Parse(string(src))
	if err != nil {
		return "", fmt.Errorf("parsing %s: %w", fileName, err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, vars); err != nil {
		return "", fmt.Errorf("rendering %s: %w", fileName, err)
	}
	return buf.String(), nil
}

// CopyTo copies all template files (including the meta file) to destDir without
// rendering through text/template. Used for scaffolding new user templates.
func CopyTo(t *Template, destDir string) error {
	return fs.WalkDir(t.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		destPath := filepath.Join(destDir, path)
		if d.IsDir() {
			return os.MkdirAll(destPath, 0o755)
		}
		src, err := fs.ReadFile(t.FS, path)
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}
		return os.WriteFile(destPath, src, 0o644)
	})
}

// Scaffold creates a new user template directory at destDir by copying base and
// rewriting the meta file with name and description. It returns an error if
// destDir already exists.
//
// The scaffolded template starts from the base's full Meta (preserving fields
// like Environments and WorktreeDir) and overrides only Name and Description.
// Extends and PostInit are cleared: the new template is standalone and omits
// unsupported legacy post_init metadata.
func Scaffold(base *Template, destDir, name, description string) error {
	if _, err := os.Stat(destDir); err == nil {
		return fmt.Errorf("destination already exists: %s", destDir)
	}
	if err := CopyTo(base, destDir); err != nil {
		_ = os.RemoveAll(destDir)
		return fmt.Errorf("copying base template: %w", err)
	}
	meta := base.Meta
	meta.Name = name
	meta.Description = description
	meta.Extends = ""  // new template is standalone, not inheriting
	meta.PostInit = "" // post_init is unsupported; keep scaffolded metadata clean
	data, err := marshalMeta(meta)
	if err != nil {
		_ = os.RemoveAll(destDir)
		return fmt.Errorf("marshaling meta: %w", err)
	}
	metaPath := filepath.Join(destDir, metaFileName)
	if err := os.WriteFile(metaPath, data, 0o644); err != nil {
		_ = os.RemoveAll(destDir)
		return fmt.Errorf("writing meta: %w", err)
	}
	return nil
}

// marshalMeta serialises a Meta value to YAML bytes.
func marshalMeta(m Meta) ([]byte, error) {
	return yaml.Marshal(m)
}

// Render applies the template to destDir using the provided vars.
// It copies all files from the template (excluding the meta file),
// rendering each file's content through text/template.
// If t.Base is set, base files are rendered first and child files overlay them.
func Render(t *Template, destDir string, vars Vars) error {
	if t.Base != nil {
		if err := renderFiles(t.Base, destDir, vars); err != nil {
			return err
		}
	}
	return renderFiles(t, destDir, vars)
}

// renderFiles renders a single template's files into destDir without following inheritance.
func renderFiles(t *Template, destDir string, vars Vars) error {
	return fs.WalkDir(t.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Skip the meta file
		if d.Name() == metaFileName {
			return nil
		}

		destPath := filepath.Join(destDir, path)

		if d.IsDir() {
			return os.MkdirAll(destPath, 0o755)
		}

		// Read source
		src, err := fs.ReadFile(t.FS, path)
		if err != nil {
			return fmt.Errorf("reading template file %s: %w", path, err)
		}

		// If .gitkeep, just create an empty file (don't render template syntax)
		if d.Name() == ".gitkeep" {
			return os.WriteFile(destPath, []byte{}, 0o644)
		}

		// Render through text/template
		tmpl, err := template.New(path).Parse(string(src))
		if err != nil {
			return fmt.Errorf("parsing template %s: %w", path, err)
		}

		// Shell scripts get executable permissions
		perm := os.FileMode(0o644)
		if strings.HasSuffix(d.Name(), ".sh") {
			perm = 0o755
		}

		f, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
		if err != nil {
			return fmt.Errorf("creating %s: %w", destPath, err)
		}
		defer f.Close()

		if err := tmpl.Execute(f, vars); err != nil {
			return fmt.Errorf("rendering template %s: %w", path, err)
		}

		return nil
	})
}

// listEmbedded discovers templates from the embedded FS.
func listEmbedded() ([]*Template, error) {
	entries, err := fs.ReadDir(embeddedTemplates, embeddedRoot)
	if err != nil {
		return nil, fmt.Errorf("reading embedded templates: %w", err)
	}

	var result []*Template
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		sub, err := fs.Sub(embeddedTemplates, filepath.Join(embeddedRoot, e.Name()))
		if err != nil {
			return nil, err
		}
		meta, err := readMeta(sub)
		if err != nil {
			return nil, fmt.Errorf("embedded template %s: %w", e.Name(), err)
		}
		result = append(result, &Template{Meta: meta, FS: sub})
	}
	return result, nil
}

// listUserDir discovers templates from a directory on disk.
// Malformed templates are skipped and reported as warnings rather than
// aborting the entire discovery.
func listUserDir(dir string) ([]*Template, []Warning, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, nil
		}
		return nil, nil, err
	}

	var result []*Template
	var warnings []Warning
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		tplDir := filepath.Join(dir, e.Name())
		sub := os.DirFS(tplDir)
		meta, err := readMeta(sub)
		if err != nil {
			warnings = append(warnings, Warning{TemplateName: e.Name(), Err: err})
			continue
		}
		result = append(result, &Template{Meta: meta, FS: sub, Dir: tplDir})
	}
	return result, warnings, nil
}

func readMeta(tplFS fs.FS) (Meta, error) {
	data, err := fs.ReadFile(tplFS, metaFileName)
	if err != nil {
		return Meta{}, fmt.Errorf("reading %s: %w", metaFileName, err)
	}
	var m Meta
	if err := yaml.Unmarshal(data, &m); err != nil {
		return Meta{}, fmt.Errorf("parsing %s: %w", metaFileName, err)
	}
	if strings.TrimSpace(m.PostInit) != "" {
		return Meta{}, fmt.Errorf("`post_init` is no longer supported; run setup scripts manually after lab creation")
	}
	if err := validateTemplateMeta(m); err != nil {
		return Meta{}, err
	}
	return m, nil
}
