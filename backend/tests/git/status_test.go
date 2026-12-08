package git_test

import (
	. "github.com/SwampPear/brood/backend/internal/git"

	"maps"
	"slices"
	"strings"
	"testing"
)

const sha = "1234567890123456789012345678901234567890"

func record(fields ...string) string { return strings.Join(fields, " ") }

func TestParseStatusReadsEveryKindOfRecord(t *testing.T) {
	stdout := strings.Join([]string{
		record("1", ".M", "N...", "100644", "100644", "100644", sha, sha, "notes/a plan.md"),
		record("1", "A.", "N...", "000000", "100644", "100644", sha, sha, "new.md"),
		record("1", "AM", "N...", "000000", "100644", "100644", sha, sha, "new-then-edited.md"),
		record("1", ".D", "N...", "100644", "100644", "000000", sha, sha, "gone.md"),
		record("1", "MD", "N...", "100644", "100644", "000000", sha, sha, "staged-then-gone.md"),
		record("2", "R.", "N...", "100644", "100644", "100644", sha, sha, "R100", "after.md"), "before.md",
		record("u", "UU", "N...", "100644", "100644", "100644", "100644", sha, sha, sha, "both.md"),
		"? untracked dir/file.md",
		"! .env",
		"! node_modules/",
		"",
	}, "\x00")
	status := ParseStatus(stdout)
	want := map[string]Change{
		"notes/a plan.md":       Modified,
		"new.md":                Added,
		"new-then-edited.md":    Added,
		"gone.md":               Removed,
		"staged-then-gone.md":   Removed,
		"after.md":              Renamed,
		"both.md":               Conflicted,
		"untracked dir/file.md": Added,
	}
	if !maps.Equal(status.Changes, want) {
		t.Errorf("got %v", status.Changes)
	}
	if !slices.Equal(status.Ignored, []string{".env", "node_modules/"}) {
		t.Errorf("got ignored %v", status.Ignored)
	}
}

func TestParseStatusOfACleanTreeIsEmpty(t *testing.T) {
	status := ParseStatus("")
	if len(status.Changes) != 0 || len(status.Ignored) != 0 {
		t.Errorf("got %v", status)
	}
}

func TestParseWorktreesReadsEveryFlag(t *testing.T) {
	stdout := strings.Join([]string{
		"worktree /r/local", "HEAD abc", "branch refs/heads/main", "",
		"worktree /r/det", "HEAD abc", "detached", "locked", "",
		"worktree /r/gone", "HEAD abc", "branch refs/heads/gone", "prunable gitdir file points to non-existent location", "",
		"worktree /elsewhere/wt", "HEAD abc", "branch refs/heads/feat/x", "", "",
	}, "\x00")
	want := []Worktree{
		{Path: "/r/local", Branch: "main"},
		{Path: "/r/det", Detached: true, Locked: true},
		{Path: "/r/gone", Branch: "gone", Prunable: true},
		{Path: "/elsewhere/wt", Branch: "feat/x"},
	}
	if got := ParseWorktrees(stdout); !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}
