// Package hooks provides a stub for running lifecycle hooks.
// In a future version, hooks will be shell scripts configurable per-lab or globally.
package hooks

// Event names for lab lifecycle hooks.
const (
	EventPostCreate    = "post-create"
	EventPreTeardown   = "pre-teardown"
	EventPostTeardown  = "post-teardown"
)

// Run executes the hook for the given event in the context of labPath.
// Currently a no-op stub.
func Run(event, labPath string) error {
	// TODO: look for .repolab/hooks/<event> script and execute it
	return nil
}
