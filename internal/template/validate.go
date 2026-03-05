package template

import (
	"fmt"
	"strings"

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
		return nil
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

	return nil
}
