package git_test

import (
	. "github.com/SwampPear/brood/backend/internal/utils/git"

	"slices"
	"strings"
	"testing"
)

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
