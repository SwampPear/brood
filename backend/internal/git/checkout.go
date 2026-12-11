package git

import (
	"fmt"
	"strings"
	"time"
)

// GitDir is a checkout's own git folder: .git in a primary checkout, and the folder its .git file points to in a linked worktree.
func GitDir(checkout string) (string, error) {
	result, err := Run(checkout, "rev-parse", "--absolute-git-dir")
	return strings.TrimSpace(result.Stdout), err
}

// CommonDir is the git folder a checkout shares with every worktree of its repository.
func CommonDir(checkout string) (string, error) {
	result, err := Run(checkout, "rev-parse", "--path-format=absolute", "--git-common-dir")
	return strings.TrimSpace(result.Stdout), err
}

// LastCommitTime is when the commit at a checkout's HEAD was made.
func LastCommitTime(checkout string) (time.Time, error) {
	result, err := Run(checkout, "log", "-1", "--format=%ct", "HEAD")
	if err != nil {
		return time.Time{}, err
	}
	var seconds int64
	if _, err := fmt.Sscan(result.Stdout, &seconds); err != nil {
		return time.Time{}, err
	}
	return time.Unix(seconds, 0), nil
}

// HasHiddenChanges answers whether any tracked file is marked skip-worktree or assume-unchanged: git status says nothing of edits to those, and git worktree remove deletes them all the same.
func HasHiddenChanges(checkout string) (bool, error) {
	listed, err := Run(checkout, "ls-files", "-v", "-z")
	if err != nil {
		return false, err
	}
	for _, entry := range strings.Split(listed.Stdout, "\x00") {
		if entry != "" && (entry[0] == 'S' || entry[0] >= 'a' && entry[0] <= 'z') {
			return true, nil
		}
	}
	return false, nil
}
