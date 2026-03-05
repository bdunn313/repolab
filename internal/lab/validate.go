package lab

import (
	"fmt"
	"strings"

	"github.com/bdunn313/repolab/internal/pathutil"
)

func validateState(s *State) error {
	if s == nil {
		return fmt.Errorf("state is nil")
	}

	envNames := make(map[string]bool, len(s.Environments))
	for i, envName := range s.Environments {
		envName = strings.TrimSpace(envName)
		if envName == "" {
			return fmt.Errorf("environments[%d].name is required", i)
		}
		if envNames[envName] {
			return fmt.Errorf("duplicate environment name %q", envName)
		}
		envNames[envName] = true
	}

	if len(s.Environments) == 0 && strings.TrimSpace(s.WorktreeDir) != "" {
		if err := pathutil.ValidateRelativePath(s.WorktreeDir); err != nil {
			return fmt.Errorf("invalid worktree_dir %q: %w", s.WorktreeDir, err)
		}
	}

	for _, repo := range s.Repos {
		if err := pathutil.ValidateRelativePath(repo.WorktreePath); err != nil {
			return fmt.Errorf("repo %q has invalid worktree_path %q: %w", repo.Name, repo.WorktreePath, err)
		}
		if len(s.Environments) == 0 {
			continue
		}
		if strings.TrimSpace(repo.Environment) == "" {
			return fmt.Errorf("repo %q is missing environment in multi-environment lab", repo.Name)
		}
		if !envNames[repo.Environment] {
			return fmt.Errorf("repo %q references unknown environment %q", repo.Name, repo.Environment)
		}
	}

	return nil
}
