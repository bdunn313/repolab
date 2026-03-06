// Package pathutil provides safe handling of untrusted relative paths.
package pathutil

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// NormalizePath expands ~ and resolves a path to an absolute, clean form.
// If the path exists on disk, symlinks are resolved via filepath.EvalSymlinks.
func NormalizePath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("path must not be empty")
	}

	// Expand ~ prefix
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("expanding home dir: %w", err)
		}
		if path == "~" {
			path = home
		} else {
			path = filepath.Join(home, path[2:])
		}
	}

	// Resolve to absolute
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolving absolute path: %w", err)
	}

	// Canonicalize symlinks when the path exists
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}

	return filepath.Clean(abs), nil
}

// ValidateRelativePath validates an untrusted relative path.
//
// Rules:
//   - path must be non-empty
//   - path must not be absolute
//   - cleaned path must not equal ".." or start with "../"
func ValidateRelativePath(rel string) error {
	rel = strings.TrimSpace(rel)
	if rel == "" {
		return fmt.Errorf("path must not be empty")
	}
	if filepath.IsAbs(rel) {
		return fmt.Errorf("path must be relative, got absolute path %q", rel)
	}

	clean := filepath.Clean(rel)
	dotDotPrefix := ".." + string(filepath.Separator)
	if clean == ".." || strings.HasPrefix(clean, dotDotPrefix) {
		return fmt.Errorf("path must not escape base directory: %q", rel)
	}
	return nil
}

// SafeJoin joins base + rel and verifies the resulting absolute path stays within base.
func SafeJoin(base, rel string) (string, error) {
	if err := ValidateRelativePath(rel); err != nil {
		return "", err
	}

	absBase, err := filepath.Abs(base)
	if err != nil {
		return "", fmt.Errorf("resolving base path: %w", err)
	}
	absBase = filepath.Clean(absBase)

	joined := filepath.Join(absBase, filepath.Clean(rel))
	absJoined, err := filepath.Abs(joined)
	if err != nil {
		return "", fmt.Errorf("resolving joined path: %w", err)
	}
	absJoined = filepath.Clean(absJoined)

	relToBase, err := filepath.Rel(absBase, absJoined)
	if err != nil {
		return "", fmt.Errorf("checking path containment: %w", err)
	}
	dotDotPrefix := ".." + string(filepath.Separator)
	if relToBase == ".." || strings.HasPrefix(relToBase, dotDotPrefix) {
		return "", fmt.Errorf("path escapes base directory: %q", rel)
	}

	return absJoined, nil
}
