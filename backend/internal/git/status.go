package git

import "strings"

type Change string

const (
	Added      Change = "added"
	Modified   Change = "modified"
	Removed    Change = "removed"
	Renamed    Change = "renamed"
	Conflicted Change = "conflicted"
)

// Status is what the working tree has done to each path, and the paths git ignores: a file by its path, a folder with a trailing slash and nothing inside it listed.
type Status struct {
	// Branch is the branch checked out, empty when HEAD is detached.
	Branch  string
	Changes map[string]Change
	Ignored []string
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
