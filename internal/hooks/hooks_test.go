package hooks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// --- isExecutable ---

func TestIsExecutable_MissingFile(t *testing.T) {
	if isExecutable("/nonexistent/path/hook-script") {
		t.Error("expected false for missing file")
	}
}

func TestIsExecutable_NonExecutable(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "hook")
	if err := os.WriteFile(f, []byte("#!/bin/sh\necho hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if isExecutable(f) {
		t.Error("expected false for file without execute bit")
	}
}

func TestIsExecutable_Executable(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "hook")
	if err := os.WriteFile(f, []byte("#!/bin/sh\necho hi"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !isExecutable(f) {
		t.Error("expected true for executable file")
	}
}

func TestIsExecutable_Directory(t *testing.T) {
	dir := t.TempDir()
	if isExecutable(dir) {
		t.Error("expected false for directory")
	}
}

// --- hookPaths ---

func TestHookPaths_LabLocalFirst(t *testing.T) {
	labDir := t.TempDir()
	paths := hookPaths("post-create", labDir)
	if len(paths) < 1 {
		t.Fatal("expected at least one path")
	}
	want := filepath.Join(labDir, ".repolab", "hooks", "post-create")
	if paths[0] != want {
		t.Errorf("hookPaths[0] = %q, want %q", paths[0], want)
	}
}

func TestHookPaths_HasGlobalFallback(t *testing.T) {
	labDir := t.TempDir()
	paths := hookPaths("pre-teardown", labDir)
	if len(paths) < 2 {
		t.Error("expected at least two paths (lab-local + global)")
	}
}

// --- Run ---

func TestRun_NoHookFound(t *testing.T) {
	dir := t.TempDir()
	if err := Run("post-create", dir); err != nil {
		t.Errorf("Run with no hook should return nil, got: %v", err)
	}
}

func TestRun_LabLocalHookExecuted(t *testing.T) {
	labDir := t.TempDir()
	hooksDir := filepath.Join(labDir, ".repolab", "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}

	marker := filepath.Join(labDir, "hook-ran")
	script := filepath.Join(hooksDir, "post-create")
	if err := os.WriteFile(script, []byte("#!/bin/sh\ntouch "+marker+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := Run("post-create", labDir); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Error("hook script was not executed (marker file missing)")
	}
}

func TestRun_LabLocalHookReceivesEnvVars(t *testing.T) {
	labDir := t.TempDir()
	hooksDir := filepath.Join(labDir, ".repolab", "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}

	outFile := filepath.Join(labDir, "env-output.txt")
	script := filepath.Join(hooksDir, "post-create")
	content := "#!/bin/sh\necho \"$REPOLAB_LAB_NAME $REPOLAB_LAB_DIR $REPOLAB_EVENT\" > " + outFile + "\n"
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := Run("post-create", labDir); err != nil {
		t.Fatalf("Run: %v", err)
	}

	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("reading hook output: %v", err)
	}
	output := strings.TrimSpace(string(data))

	if !strings.Contains(output, filepath.Base(labDir)) {
		t.Errorf("REPOLAB_LAB_NAME missing from hook output: %q", output)
	}
	if !strings.Contains(output, labDir) {
		t.Errorf("REPOLAB_LAB_DIR missing from hook output: %q", output)
	}
	if !strings.Contains(output, "post-create") {
		t.Errorf("REPOLAB_EVENT missing from hook output: %q", output)
	}
}

func TestRun_NonZeroExitReturnsNil(t *testing.T) {
	labDir := t.TempDir()
	hooksDir := filepath.Join(labDir, ".repolab", "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}

	script := filepath.Join(hooksDir, "pre-teardown")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nexit 2\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	// A non-zero hook exit should print a warning but never return an error.
	if err := Run("pre-teardown", labDir); err != nil {
		t.Errorf("expected nil for non-zero hook exit, got: %v", err)
	}
}

func TestRun_NonExecutableHookSkipped(t *testing.T) {
	labDir := t.TempDir()
	hooksDir := filepath.Join(labDir, ".repolab", "hooks")
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		t.Fatal(err)
	}

	// Write a hook without the execute bit — it should be silently ignored.
	marker := filepath.Join(labDir, "should-not-exist")
	script := filepath.Join(hooksDir, "post-create")
	if err := os.WriteFile(script, []byte("#!/bin/sh\ntouch "+marker+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Run("post-create", labDir); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("non-executable hook must not be run")
	}
}
