// Package hooks runs lifecycle hook scripts at key points in the lab lifecycle.
// Hook scripts are looked up in the lab-local directory first, then the global
// config directory. Scripts must be executable; missing hooks are silently skipped.
package hooks

import (
	"fmt"
	"os"
	osexec "os/exec"
	"path/filepath"

	"github.com/bdunn313/repolab/internal/config"
)

// Event names for lab lifecycle hooks.
const (
	EventPostCreate    = "post-create"
	EventPreTeardown   = "pre-teardown"
	EventPostTeardown  = "post-teardown"
	EventPostAddRepo   = "post-add-repo"
	EventPostRemoveRepo = "post-remove-repo"
)

// Run executes the hook for the given event in the context of labPath.
// It searches for an executable script in the lab-local hooks directory first,
// then the global config hooks directory, and runs the first one found.
// A non-zero exit is printed as a warning to stderr but does not return an error.
func Run(event, labPath string) error {
	for _, p := range hookPaths(event, labPath) {
		if isExecutable(p) {
			return exec(p, labPath, event)
		}
	}
	return nil
}

// hookPaths returns the candidate hook script paths in priority order.
func hookPaths(event, labPath string) []string {
	cfgDir, _ := config.Dir()
	return []string{
		filepath.Join(labPath, ".repolab", "hooks", event),
		filepath.Join(cfgDir, "hooks", event),
	}
}

// isExecutable reports whether path exists, is a regular file, and is executable.
func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir() && info.Mode()&0o111 != 0
}

// exec runs the hook script with the standard repolab environment variables.
// Non-zero exit is printed as a warning; the function always returns nil.
func exec(scriptPath, labPath, event string) error {
	cmd := osexec.Command(scriptPath)
	cmd.Env = append(os.Environ(),
		"REPOLAB_LAB_DIR="+labPath,
		"REPOLAB_EVENT="+event,
		"REPOLAB_LAB_NAME="+filepath.Base(labPath),
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = labPath
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: hook %q exited with error: %v\n", event, err)
	}
	return nil
}
