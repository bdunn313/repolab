package lab

import (
	"path/filepath"

	igit "github.com/bdunn313/repolab/internal/git"
	itemplate "github.com/bdunn313/repolab/internal/template"
)

// BuildVars builds template variables for a lab, handling both single-env and
// multi-env templates. For single-env templates, Vars.Repos is populated.
// For multi-env templates, Vars.Environments is populated instead.
//
// This is the single source of truth for preview rendering and lab creation,
// ensuring parity between the AGENTS.md preview shown during `lab create`
// and the files actually produced.
func BuildVars(labName string, repoPaths []string, tpl *itemplate.Template) itemplate.Vars {
	if len(tpl.Meta.Environments) > 0 {
		return buildMultiEnvVars(labName, repoPaths, tpl)
	}
	return buildSingleEnvVars(labName, repoPaths, tpl)
}

func buildSingleEnvVars(labName string, repoPaths []string, tpl *itemplate.Template) itemplate.Vars {
	repos := make([]itemplate.RepoVar, 0, len(repoPaths))
	for _, repoPath := range repoPaths {
		name := igit.RepoName(repoPath)
		worktreeRelPath := filepath.Clean(filepath.Join(tpl.Meta.WorktreeDir, name))
		branch := igit.BranchName(labName, name)
		repos = append(repos, itemplate.RepoVar{
			Name:         name,
			Path:         repoPath,
			WorktreePath: worktreeRelPath,
			Branch:       branch,
		})
	}
	return itemplate.NewVars(labName, repos)
}

func buildMultiEnvVars(labName string, repoPaths []string, tpl *itemplate.Template) itemplate.Vars {
	envVars := make([]itemplate.EnvVar, 0, len(tpl.Meta.Environments))
	for _, env := range tpl.Meta.Environments {
		envRepos := make([]itemplate.RepoVar, 0, len(repoPaths))
		for _, repoPath := range repoPaths {
			name := igit.RepoName(repoPath)
			worktreeRelPath := filepath.Clean(filepath.Join(env.WorktreeDir, name))
			branch := igit.EnvBranchName(labName, env.Name, name)
			envRepos = append(envRepos, itemplate.RepoVar{
				Name:         name,
				Path:         repoPath,
				WorktreePath: worktreeRelPath,
				Branch:       branch,
			})
		}
		envVars = append(envVars, itemplate.EnvVar{Name: env.Name, Repos: envRepos})
	}
	vars := itemplate.NewVars(labName, nil)
	vars.Environments = envVars
	return vars
}
