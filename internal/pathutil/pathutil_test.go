package pathutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizePath_Empty(t *testing.T) {
	_, err := NormalizePath("")
	if err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestNormalizePath_Whitespace(t *testing.T) {
	_, err := NormalizePath("   ")
	if err == nil {
		t.Fatal("expected error for whitespace-only path")
	}
}

func resolveDir(t *testing.T, dir string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

func TestNormalizePath_RelativeBecomesAbsolute(t *testing.T) {
	dir := resolveDir(t, t.TempDir())
	sub := filepath.Join(dir, "myrepo")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	orig, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(orig) })
	os.Chdir(dir)

	got, err := NormalizePath("myrepo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !filepath.IsAbs(got) {
		t.Fatalf("expected absolute path, got %q", got)
	}
	if got != sub {
		t.Fatalf("expected %q, got %q", sub, got)
	}
}

func TestNormalizePath_TildeExpansion(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("cannot determine home dir")
	}

	got, err := NormalizePath("~/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != filepath.Clean(home) {
		t.Fatalf("expected %q, got %q", home, got)
	}
}

func TestNormalizePath_TildeAlone(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("cannot determine home dir")
	}

	got, err := NormalizePath("~")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != filepath.Clean(home) {
		t.Fatalf("expected %q, got %q", home, got)
	}
}

func TestNormalizePath_SymlinkResolution(t *testing.T) {
	dir := resolveDir(t, t.TempDir())
	real := filepath.Join(dir, "real")
	link := filepath.Join(dir, "link")

	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlinks not supported")
	}

	got, err := NormalizePath(link)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != real {
		t.Fatalf("expected symlink resolved to %q, got %q", real, got)
	}
}

func TestNormalizePath_DuplicatePathsNormalizeSame(t *testing.T) {
	dir := resolveDir(t, t.TempDir())
	sub := filepath.Join(dir, "repo")
	if err := os.Mkdir(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	orig, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(orig) })
	os.Chdir(dir)

	// These different representations should all normalize to the same path
	inputs := []string{
		sub,                                  // absolute
		"repo",                               // relative
		filepath.Join(dir, ".", "repo"),       // with dot
		filepath.Join(dir, "repo", "..", "repo"), // with dotdot
	}

	var results []string
	for _, in := range inputs {
		got, err := NormalizePath(in)
		if err != nil {
			t.Fatalf("NormalizePath(%q): %v", in, err)
		}
		results = append(results, got)
	}

	for i := 1; i < len(results); i++ {
		if results[i] != results[0] {
			t.Errorf("input %q normalized to %q, expected %q", inputs[i], results[i], results[0])
		}
	}
}

func TestNormalizePath_NonExistentPath(t *testing.T) {
	// Non-existent paths should still normalize (just skip EvalSymlinks)
	got, err := NormalizePath("/tmp/does-not-exist-repolab-test-xyz")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !filepath.IsAbs(got) {
		t.Fatalf("expected absolute path, got %q", got)
	}
}

func TestValidateRelativePath(t *testing.T) {
	cases := []struct {
		name    string
		rel     string
		wantErr bool
	}{
		{"simple relative", "repos/foo", false},
		{"single segment", "file.txt", false},
		{"inner dotdot resolves", "a/b/../c", false},
		{"empty", "", true},
		{"whitespace only", "   ", true},
		{"absolute path", "/etc/passwd", true},
		{"leading dotdot", "../escape", true},
		{"dotdot alone", "..", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateRelativePath(tc.rel)
			if tc.wantErr && err == nil {
				t.Errorf("ValidateRelativePath(%q) = nil, want error", tc.rel)
			}
			if !tc.wantErr && err != nil {
				t.Errorf("ValidateRelativePath(%q) = %v, want nil", tc.rel, err)
			}
		})
	}
}

func TestSafeJoin_Valid(t *testing.T) {
	base := resolveDir(t, t.TempDir())
	got, err := SafeJoin(base, "repos/foo")
	if err != nil {
		t.Fatalf("SafeJoin: %v", err)
	}
	want := filepath.Join(base, "repos", "foo")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSafeJoin_Escapes(t *testing.T) {
	base := resolveDir(t, t.TempDir())
	cases := []string{
		"../escape",
		"..",
		"/abs/path",
		"",
	}
	for _, rel := range cases {
		if _, err := SafeJoin(base, rel); err == nil {
			t.Errorf("SafeJoin(%q, %q) = nil, want error", base, rel)
		}
	}
}

func TestSafeJoin_InnerDotdotStaysInBase(t *testing.T) {
	base := resolveDir(t, t.TempDir())
	// "a/b/../c" cleans to "a/c" — stays under base.
	got, err := SafeJoin(base, "a/b/../c")
	if err != nil {
		t.Fatalf("SafeJoin: %v", err)
	}
	want := filepath.Join(base, "a", "c")
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
