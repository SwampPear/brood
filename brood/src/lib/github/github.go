package github

import (
	"slices"
	"strings"
)

// What can be opened in a repo.
type Opened string

const (
	OpenedPullRequest Opened = "pull_request"
	OpenedIssue       Opened = "issue"
)

// What was opened in a repo since a poll.
type News struct {
	Numbers []uint64 // oldest first
	Highest uint64   // where the next poll starts from: 0 in a repo with nothing opened yet
}

// GitHub, asked through the gh command, so the login is the person's own.
type GitHub struct {
	program string // the gh command, as a name on the PATH or a path
}

// Returns GitHub as the program reaches it.
func New(program string) *GitHub {
	return &GitHub{program: program}
}

// Returns what people with a say in the repo opened after the highest number seen. A first poll has seen none, so it answers none and only marks the place.
func (g *GitHub) OpenedSince(repo string, opened Opened, seen *uint64) (News, error) {
	// read the pages back to the last seen
	found, err := g.listedSince(repo, opened, seen)
	if err != nil {
		return News{}, err
	}

	// keep what is new and whose author is trusted
	var news News
	if seen != nil {
		news.Highest = *seen
	}
	for _, one := range found {
		news.Highest = max(news.Highest, one.Number)
		if seen != nil && one.Number > *seen && one.starts(opened) {
			news.Numbers = append(news.Numbers, one.Number)
		}
	}

	// one opened between two pages moves the rest along, so a number can come twice
	slices.Sort(news.Numbers)
	news.Numbers = slices.Compact(news.Numbers)

	return news, nil
}

// Reports whether this is a repo written as owner/name. It goes into a path GitHub is asked for, so nothing else is let through.
func IsRepo(text string) bool {
	owner, name, found := strings.Cut(text, "/")

	return found && isWord(owner, "-_") && isWord(name, "-_.") && name != "." && name != ".."
}

// Reports whether the word is one or more ASCII letters, digits and the marks.
func isWord(word, marks string) bool {
	for _, one := range word {
		isLetter := one >= 'a' && one <= 'z' || one >= 'A' && one <= 'Z'
		isDigit := one >= '0' && one <= '9'
		if !isLetter && !isDigit && !strings.ContainsRune(marks, one) {
			return false
		}
	}

	return word != ""
}
