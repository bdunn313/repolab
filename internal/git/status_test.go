package git

import "testing"

func TestParsePortelain_clean(t *testing.T) {
	if parsePortelain("") {
		t.Error("expected false for empty output")
	}
	if parsePortelain("   \n") {
		t.Error("expected false for whitespace-only output")
	}
}

func TestParsePortelain_dirty(t *testing.T) {
	if !parsePortelain(" M file.go\n?? new.go\n") {
		t.Error("expected true for non-empty porcelain output")
	}
	if !parsePortelain("M  staged.go") {
		t.Error("expected true for single modified file")
	}
}

func TestParseCommitLines_empty(t *testing.T) {
	if got := parseCommitLines(""); got != nil {
		t.Errorf("expected nil for empty output, got %v", got)
	}
	if got := parseCommitLines("  \n"); got != nil {
		t.Errorf("expected nil for whitespace-only output, got %v", got)
	}
}

func TestParseCommitLines_commits(t *testing.T) {
	out := "abc1234 add feature X\ndef5678 wip: refactor Y\n"
	got := parseCommitLines(out)
	if len(got) != 2 {
		t.Fatalf("expected 2 commits, got %d: %v", len(got), got)
	}
	if got[0] != "abc1234 add feature X" {
		t.Errorf("unexpected first line: %q", got[0])
	}
	if got[1] != "def5678 wip: refactor Y" {
		t.Errorf("unexpected second line: %q", got[1])
	}
}

func TestWorktreeStatus_IsClean(t *testing.T) {
	// zero value should be clean
	var s WorktreeStatus
	if !s.IsClean() {
		t.Error("zero-value WorktreeStatus should be clean")
	}

	// uncommitted files
	s = WorktreeStatus{UncommittedFiles: true}
	if s.IsClean() {
		t.Error("WorktreeStatus with UncommittedFiles should not be clean")
	}

	// no upstream
	s = WorktreeStatus{NoUpstream: true}
	if s.IsClean() {
		t.Error("WorktreeStatus with NoUpstream should not be clean")
	}

	// unmerged commits
	s = WorktreeStatus{UnmergedCommits: []string{"abc1234 something"}}
	if s.IsClean() {
		t.Error("WorktreeStatus with UnmergedCommits should not be clean")
	}

	// out of date commits
	s = WorktreeStatus{OutOfDateCommits: []string{"111aaaa remote change"}}
	if s.IsClean() {
		t.Error("WorktreeStatus with OutOfDateCommits should not be clean")
	}
}
