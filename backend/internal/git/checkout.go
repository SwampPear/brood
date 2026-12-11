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

// StatusOf takes no optional lock: it runs on every change brood hears, and git status otherwise takes index.lock to refresh the index, which can fail the user's own commit or rebase in a terminal and, rewriting the index, makes a change of its own for the watcher to hear.
func StatusOf(checkout string) (Status, error) {
	result, err := Run(checkout, "--no-optional-locks", "status", "--porcelain=v2", "-z", "--branch", "--untracked-files=all", "--ignored=matching")
	if err != nil {
		return Status{}, err
	}
	return ParseStatus(result.Stdout), nil
}

// ParseStatus reads porcelain v2 with -z, where a path is whatever follows a record's fixed fields, spaces and all, and a rename's old path is a record of its own.
func ParseStatus(stdout string) Status {
	status := Status{Changes: map[string]Change{}, Ignored: []string{}}
	records := strings.Split(stdout, "\x00")
	for index := 0; index < len(records); index++ {
		record := records[index]
		if len(record) < 2 {
			continue
		}
		switch record[0] {
		case '#':
			if head, isHead := strings.CutPrefix(record, "# branch.head "); isHead && head != "(detached)" {
				status.Branch = head
			}
		case '1':
			status.Changes[afterSpaces(record, 8)] = changeOf(record[2:4])
		case '2':
			status.Changes[afterSpaces(record, 9)] = Renamed
			index++
		case 'u':
			status.Changes[afterSpaces(record, 10)] = Conflicted
		case '?':
			status.Changes[record[2:]] = Added
		case '!':
			status.Ignored = append(status.Ignored, record[2:])
		}
	}
	return status
}

func afterSpaces(record string, spaces int) string {
	fields := strings.SplitN(record, " ", spaces+1)
	if len(fields) <= spaces {
		return ""
	}
	return fields[spaces]
}

// changeOf is the one change a row can show of the two git reports, staged and unstaged, since the sidebar has no staging of its own: gone anywhere is gone, new anywhere is new, anything else is modified.
func changeOf(xy string) Change {
	switch {
	case strings.Contains(xy, "D"):
		return Removed
	case strings.Contains(xy, "A"):
		return Added
	}
	return Modified
}

// Ignored answers which of the paths, relative to the checkout, git ignores. A path a negated pattern matches is not ignored: git check-ignore lists it all the same, so the pattern is read.
func Ignored(checkout string, paths []string) (map[string]bool, error) {
	result, err := run(DefaultTimeout, checkout, strings.Join(paths, "\x00")+"\x00", []string{"--no-optional-locks", "check-ignore", "--stdin", "--verbose", "--non-matching", "-z"})
	// check-ignore exits 1 when no path matched any pattern, which is an answer.
	if err != nil && result.Code != 1 {
		return nil, err
	}
	ignored := map[string]bool{}
	fields := strings.Split(result.Stdout, "\x00")
	for index := 0; index+3 < len(fields); index += 4 {
		source, pattern, path := fields[index], fields[index+2], fields[index+3]
		ignored[path] = source != "" && !strings.HasPrefix(pattern, "!")
	}
	return ignored, nil
}
