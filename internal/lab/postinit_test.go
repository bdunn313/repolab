package lab

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRunPostInit_NoScript(t *testing.T) {
	// Empty scriptRelPath means no post_init — should be a no-op at the call site.
	// runPostInit itself doesn't guard against this; callers skip it.
	// This test verifies the function signature and that a missing script returns an error
	// (not a silent success), which is the correct behaviour for a misconfigured post_init.
	dir := t.TempDir()
	err := runPostInit("nonexistent.sh", dir, "test-lab")
	if err == nil {
		t.Error("expected error for missing post_init script")
	}
}

func TestRunPostInit_RunsScript(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran.txt")

	// Write a simple executable script that creates a marker file.
	script := "#!/bin/sh\ntouch \"$REPOLAB_LAB_DIR/ran.txt\"\n"
	scriptPath := filepath.Join(dir, "setup.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		t.Fatalf("writing script: %v", err)
	}

	if err := runPostInit("setup.sh", dir, "test-lab"); err != nil {
		t.Fatalf("runPostInit: %v", err)
	}

	if _, err := os.Stat(marker); err != nil {
		t.Errorf("expected marker file created by post_init script: %v", err)
	}
}

func TestRunPostInit_ReceivesEnvVars(t *testing.T) {
	dir := t.TempDir()
	outputFile := filepath.Join(dir, "env.txt")

	// Write a script that dumps the env vars we care about.
	script := "#!/bin/sh\necho \"name=$REPOLAB_LAB_NAME\" > \"$REPOLAB_LAB_DIR/env.txt\"\n"
	scriptPath := filepath.Join(dir, "check-env.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		t.Fatalf("writing script: %v", err)
	}

	if err := runPostInit("check-env.sh", dir, "my-lab"); err != nil {
		t.Fatalf("runPostInit: %v", err)
	}

	data, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("reading env output: %v", err)
	}
	got := string(data)
	if got != "name=my-lab\n" {
		t.Errorf("expected REPOLAB_LAB_NAME=my-lab in output, got: %q", got)
	}
}

func TestRunPostInit_NonZeroExitReturnsError(t *testing.T) {
	dir := t.TempDir()

	script := "#!/bin/sh\nexit 1\n"
	scriptPath := filepath.Join(dir, "fail.sh")
	if err := os.WriteFile(scriptPath, []byte(script), 0o755); err != nil {
		t.Fatalf("writing script: %v", err)
	}

	err := runPostInit("fail.sh", dir, "test-lab")
	if err == nil {
		t.Error("expected error for non-zero exit from post_init script")
	}
}
