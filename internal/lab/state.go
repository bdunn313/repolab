package lab

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

const stateFileName = ".repolab.yml"

// RepoState holds the worktree details for a single repo in a lab.
type RepoState struct {
	Name         string `yaml:"name"`
	Path         string `yaml:"path"`
	WorktreePath string `yaml:"worktree_path"` // relative to lab dir
	Branch       string `yaml:"branch"`
	// Environment is the name of the A/B environment this worktree belongs to.
	// Empty for single-environment labs.
	Environment string `yaml:"environment,omitempty"`
}

// State is the lab's persisted metadata file.
type State struct {
	Name         string            `yaml:"name"`
	CreatedAt    time.Time         `yaml:"created_at"`
	Template     string            `yaml:"template"`
	BranchFormat string            `yaml:"branch_format,omitempty"`
	WorktreeDir  string            `yaml:"worktree_dir,omitempty"`
	Environments []string          `yaml:"environments,omitempty"`
	CustomVars   map[string]string `yaml:"custom_vars,omitempty"`
	Repos        []RepoState       `yaml:"repos"`
}

// StateFilePath returns the path to the state file inside the lab directory.
func StateFilePath(labDir string) string {
	return filepath.Join(labDir, stateFileName)
}

// WriteState writes the lab state to .repolab.yml inside labDir.
func WriteState(labDir string, s *State) error {
	data, err := yaml.Marshal(s)
	if err != nil {
		return fmt.Errorf("marshaling lab state: %w", err)
	}
	return os.WriteFile(StateFilePath(labDir), data, 0o644)
}

// ReadState reads .repolab.yml from labDir.
func ReadState(labDir string) (*State, error) {
	data, err := os.ReadFile(StateFilePath(labDir))
	if err != nil {
		return nil, fmt.Errorf("reading lab state: %w", err)
	}
	var s State
	if err := yaml.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("parsing lab state: %w", err)
	}
	if err := validateState(&s); err != nil {
		return nil, fmt.Errorf("validating lab state: %w", err)
	}
	return &s, nil
}
