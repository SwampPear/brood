package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// How long gh may take to answer before it is given up on.
const requestTimeLimit = 30 * time.Second

// The most GitHub lists at once.
const perPage = 100

// What gh exits with when it has no login.
const notSignedIn = 4

// Who has a say in a repo, as GitHub names what ties an author to it.
var trustedAuthors = []string{"OWNER", "MEMBER", "COLLABORATOR"}

// One thing GitHub lists. Its title, branch and body are whatever its author wrote, and would reach an agent nobody watches, so they are not read.
type listed struct {
	Number            uint64    `json:"number"`
	AuthorAssociation string    `json:"author_association"`
	PullRequest       *struct{} `json:"pull_request"` // set on a pull request that GitHub lists among the issues
}

// Reports whether this is of the kind asked for and its author has a say in the repo.
func (l listed) starts(opened Opened) bool {
	isKind := opened == OpenedPullRequest || l.PullRequest == nil

	return isKind && slices.Contains(trustedAuthors, l.AuthorAssociation)
}

// Returns what the repo lists, newest first, back to the page that holds the highest number seen. A first poll reads one page.
func (g *GitHub) listedSince(repo string, opened Opened, seen *uint64) ([]listed, error) {
	var all []listed
	for page := 1; ; page++ {
		// read the page
		found, err := g.page(repo, opened, page)
		if err != nil {
			return nil, err
		}
		all = append(all, found...)

		// stop at the last page, or the one that reaches what was seen
		if len(found) < perPage || seen == nil || reaches(found, *seen) {
			return all, nil
		}
	}
}

// Reports whether any of these was opened no later than the highest number seen.
func reaches(found []listed, seen uint64) bool {
	return slices.ContainsFunc(found, func(one listed) bool { return one.Number <= seen })
}

// Returns one page of what the repo lists, newest first.
func (g *GitHub) page(repo string, opened Opened, page int) ([]listed, error) {
	// ask gh, which is given up on after a while
	list := "issues"
	if opened == OpenedPullRequest {
		list = "pulls"
	}
	path := fmt.Sprintf("repos/%s/%s?state=all&sort=created&direction=desc&per_page=%d&page=%d", repo, list, perPage, page)
	limited, cancel := context.WithTimeout(context.Background(), requestTimeLimit)
	defer cancel()
	var refused bytes.Buffer
	command := exec.CommandContext(limited, g.program, "api", "--hostname", "github.com", path)
	command.Stderr = &refused
	command.WaitDelay = time.Second
	answer, err := command.Output()
	if err != nil {
		return nil, refusal(err, refused.String())
	}

	// read its answer
	var found []listed
	if err := json.Unmarshal(answer, &found); err != nil {
		return nil, errors.New("GitHub's answer could not be read")
	}

	return found, nil
}

// Words a failure without what gh or GitHub wrote, which could be anybody's words.
func refusal(err error, refused string) error {
	// gh did not run, or ran without a login
	var exited *exec.ExitError
	switch {
	case errors.Is(err, exec.ErrNotFound), errors.Is(err, fs.ErrNotExist):
		return errors.New("reaching GitHub needs its gh command, which is not installed")
	case !errors.As(err, &exited):
		return errors.New("GitHub could not be reached")
	case exited.ExitCode() == notSignedIn:
		return errors.New("nobody is signed in to GitHub: run gh auth login in a terminal")
	}

	// GitHub refused
	switch status := httpStatus(refused); status {
	case 0:
		return errors.New("GitHub could not be reached")
	case 401:
		return errors.New("GitHub no longer takes this login: run gh auth login in a terminal")
	case 404:
		return failure.NotFound("GitHub has no such repo that this login can read")
	default:
		return fmt.Errorf("GitHub answered with an error, %d", status)
	}
}

// Returns the HTTP status gh wrote last, as in (HTTP 404), or 0 when it wrote none.
func httpStatus(refused string) int {
	at := strings.LastIndex(refused, "(HTTP ")
	if at < 0 {
		return 0
	}
	digits, _, closed := strings.Cut(refused[at+len("(HTTP "):], ")")
	status, err := strconv.Atoi(digits)
	if !closed || err != nil {
		return 0
	}

	return status
}
