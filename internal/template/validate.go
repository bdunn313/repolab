package template

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/bdunn313/repolab/internal/pathutil"
)

func validateTemplateMeta(meta Meta) error {
	if strings.TrimSpace(meta.Name) == "" {
		return fmt.Errorf("template name is required")
	}
	if strings.TrimSpace(meta.Description) == "" {
		return fmt.Errorf("template description is required")
	}

	if len(meta.Environments) == 0 {
		if err := pathutil.ValidateRelativePath(meta.WorktreeDir); err != nil {
			return fmt.Errorf("invalid worktree_dir %q: %w", meta.WorktreeDir, err)
		}
		return validateVariables(meta.Variables)
	}

	seenEnvNames := make(map[string]bool, len(meta.Environments))
	for i, env := range meta.Environments {
		envName := strings.TrimSpace(env.Name)
		if envName == "" {
			return fmt.Errorf("environments[%d].name is required", i)
		}
		if seenEnvNames[envName] {
			return fmt.Errorf("duplicate environment name %q", envName)
		}
		seenEnvNames[envName] = true

		if err := pathutil.ValidateRelativePath(env.WorktreeDir); err != nil {
			return fmt.Errorf("environments[%d].worktree_dir is invalid: %w", i, err)
		}
	}

	if err := validateVariables(meta.Variables); err != nil {
		return err
	}

	return nil
}

// isGoIdentifier checks that s is a valid Go identifier (used in templates).
func isGoIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		if i == 0 {
			if !unicode.IsLetter(r) && r != '_' {
				return false
			}
		} else {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
				return false
			}
		}
	}
	return true
}

func validateVariables(vars []VarSpec) error {
	seen := make(map[string]bool, len(vars))
	for i, v := range vars {
		name := strings.TrimSpace(v.Name)
		if name == "" {
			return fmt.Errorf("variables[%d].name is required", i)
		}
		if !isGoIdentifier(name) {
			return fmt.Errorf("variables[%d].name %q is not a valid identifier", i, name)
		}
		if strings.TrimSpace(v.Description) == "" {
			return fmt.Errorf("variables[%d].description is required", i)
		}
		if seen[name] {
			return fmt.Errorf("duplicate variable name %q", name)
		}
		seen[name] = true

		typ := v.Type
		if typ == "" {
			typ = "string"
		}
		if typ != "string" && typ != "select" {
			return fmt.Errorf("variables[%d].type must be \"string\" or \"select\", got %q", i, typ)
		}
		if typ == "select" {
			if len(v.Options) == 0 {
				return fmt.Errorf("variables[%d] (%s): select type requires at least one option", i, name)
			}
			if v.Default != "" {
				found := false
				for _, opt := range v.Options {
					if opt == v.Default {
						found = true
						break
					}
				}
				if !found {
					return fmt.Errorf("variables[%d] (%s): default %q is not one of the options", i, name, v.Default)
				}
			}
		}
	}
	return nil
}
