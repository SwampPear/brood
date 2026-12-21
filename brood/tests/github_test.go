package tests

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SwampPear/brood/brood/src/lib/github"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// Stands in for gh: answers each page from a file beside it, or fails as the refusal file says.
const fakeGH = `#!/bin/sh
here=$(dirname "$0")
echo "$*" >> "$here/asked"
if [ -f "$here/refusal" ]; then . "$here/refusal"; fi
for path; do :; done
list=${path%%\?*}
page="$here/${list##*/}-${path##*page=}.json"
if [ -f "$page" ]; then cat "$page"; else echo '[]'; fi
`

// What a refusal prints, which no error may repeat.
const writtenByGitHub = "words GitHub wrote"

// One thing a fake repo lists, as GitHub writes it.
type openedOnGitHub struct {
	Number            uint64            `json:"number"`
	Title             string            `json:"title"`
	AuthorAssociation string            `json:"author_association"`
	PullRequest       map[string]string `json:"pull_request,omitempty"`
}

// A repo on a fake GitHub, reached through a fake gh in a folder of its own.
type gitHubRepo struct {
	t      *testing.T
	folder string
	pulls  []openedOnGitHub // newest first, as are the issues
	issues []openedOnGitHub
}

// Returns an empty repo, with its fake gh.
func newGitHubRepo(t *testing.T) *gitHubRepo {
	t.Helper()
	repo := &gitHubRepo{t: t, folder: t.TempDir()}
	if err := os.WriteFile(repo.program(), []byte(fakeGH), 0o755); err != nil {
		t.Fatal(err)
	}
	return repo
}

// Returns where the repo's fake gh is.
func (r *gitHubRepo) program() string {
	return filepath.Join(r.folder, "gh")
}

// Writes what the repo lists as the pages the fake gh answers with.
func (r *gitHubRepo) save() {
	r.t.Helper()
	for name, list := range map[string][]openedOnGitHub{"pulls": r.pulls, "issues": r.issues} {
		page := 1
		for chunk := range slices.Chunk(list, 100) {
			written, err := json.Marshal(chunk)
			if err != nil {
				r.t.Fatal(err)
			}
			file := filepath.Join(r.folder, fmt.Sprintf("%s-%d.json", name, page))
			if err := os.WriteFile(file, written, 0o644); err != nil {
				r.t.Fatal(err)
			}
			page++
		}
	}
}

// Opens a pull request, which GitHub lists among the issues too.
func (r *gitHubRepo) openPullRequest(number uint64, author string) {
	r.t.Helper()
	one := openedOnGitHub{Number: number, Title: "a title", AuthorAssociation: author}
	r.pulls = slices.Insert(r.pulls, 0, one)
	one.PullRequest = map[string]string{"url": "a url"}
	r.issues = slices.Insert(r.issues, 0, one)
	r.save()
}

// Opens an issue as the repo's owner.
func (r *gitHubRepo) openIssue(number uint64) {
	r.t.Helper()
	r.issues = slices.Insert(r.issues, 0, openedOnGitHub{Number: number, Title: "a title", AuthorAssociation: "OWNER"})
	r.save()
}

// Makes the fake gh run this script before it answers.
func (r *gitHubRepo) refuse(script string) {
	r.t.Helper()
	if err := os.WriteFile(filepath.Join(r.folder, "refusal"), []byte(script), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// Returns the arguments of each call the fake gh took.
func (r *gitHubRepo) asked() []string {
	r.t.Helper()
	asked, err := os.ReadFile(filepath.Join(r.folder, "asked"))
	if err != nil {
		r.t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(asked)), "\n")
}

// Polls the repo, which must answer, and checks the numbers and the highest it answers with.
func (r *gitHubRepo) expectNews(opened github.Opened, seen *uint64, numbers []uint64, highest uint64) {
	r.t.Helper()
	news, err := github.New(r.program()).OpenedSince("o/r", opened, seen)
	if err != nil {
		r.t.Fatal(err)
	}
	if !slices.Equal(news.Numbers, numbers) || news.Highest != highest {
		r.t.Fatalf("the poll answered %v up to %d, not %v up to %d", news.Numbers, news.Highest, numbers, highest)
	}
}

// Polls the repo for pull requests, which must fail, and returns the error.
func (r *gitHubRepo) refusal() error {
	r.t.Helper()
	_, err := github.New(r.program()).OpenedSince("o/r", github.OpenedPullRequest, seenUpTo(1))
	if err == nil {
		r.t.Fatal("the poll answered, and should have failed")
	}
	return err
}

// Returns the highest number a poll has seen.
func seenUpTo(number uint64) *uint64 {
	return &number
}

// Returns each number from the first to the last.
func numbersFrom(first, last uint64) []uint64 {
	var numbers []uint64
	for number := first; number <= last; number++ {
		numbers = append(numbers, number)
	}
	return numbers
}

func TestEachThingOpenedSinceTheLastPollIsAnsweredOnceOldestFirst(t *testing.T) {
	repo := newGitHubRepo(t)
	repo.openPullRequest(1, "OWNER")
	repo.expectNews(github.OpenedPullRequest, nil, nil, 1)
	repo.openPullRequest(3, "MEMBER")
	repo.openPullRequest(4, "COLLABORATOR")
	repo.expectNews(github.OpenedPullRequest, seenUpTo(1), []uint64{3, 4}, 4)
	repo.expectNews(github.OpenedPullRequest, seenUpTo(4), nil, 4)
	want := "api --hostname github.com repos/o/r/pulls?state=all&sort=created&direction=desc&per_page=100&page=1"
	if asked := repo.asked()[0]; asked != want {
		t.Fatalf("gh was asked %q, not %q", asked, want)
	}
}

func TestTheFirstThingOpenedInAnEmptyRepoIsAnswered(t *testing.T) {
	repo := newGitHubRepo(t)
	repo.expectNews(github.OpenedPullRequest, nil, nil, 0)
	repo.openPullRequest(1, "OWNER")
	repo.expectNews(github.OpenedPullRequest, seenUpTo(0), []uint64{1}, 1)
}

func TestPagesAreReadBackToTheLastSeenAndAFirstPollReadsOne(t *testing.T) {
	repo := newGitHubRepo(t)
	for number := uint64(1); number <= 250; number++ {
		repo.openPullRequest(number, "OWNER")
	}
	repo.expectNews(github.OpenedPullRequest, nil, nil, 250)
	if asked := len(repo.asked()); asked != 1 {
		t.Fatalf("a first poll asked for %d pages, not 1", asked)
	}
	repo.expectNews(github.OpenedPullRequest, seenUpTo(120), numbersFrom(121, 250), 250)
	if asked := len(repo.asked()); asked != 3 {
		t.Fatalf("the two polls asked for %d pages, not 3", asked)
	}
}

func TestOneListedOnTwoPagesIsAnsweredOnce(t *testing.T) {
	repo := newGitHubRepo(t)
	for number := uint64(1); number <= 150; number++ {
		repo.openPullRequest(number, "OWNER")
	}
	repo.pulls = slices.Insert(repo.pulls, 100, repo.pulls[99])
	repo.save()
	repo.expectNews(github.OpenedPullRequest, seenUpTo(10), numbersFrom(11, 150), 150)
}

func TestPullRequestsListedAmongTheIssuesArePassedOver(t *testing.T) {
	repo := newGitHubRepo(t)
	repo.openIssue(1)
	repo.openIssue(2)
	repo.openPullRequest(3, "OWNER")
	repo.expectNews(github.OpenedIssue, seenUpTo(1), []uint64{2}, 3)
}

func TestAnOutsidersIsPassedOverAndStillMovesTheHighestOn(t *testing.T) {
	repo := newGitHubRepo(t)
	repo.openPullRequest(1, "OWNER")
	repo.openPullRequest(2, "OWNER")
	repo.openPullRequest(3, "CONTRIBUTOR")
	repo.openPullRequest(4, "NONE")
	repo.expectNews(github.OpenedPullRequest, seenUpTo(1), []uint64{2}, 4)
}

func TestEachGitHubFailureHasItsOwnWordsAndNoneOfGitHubs(t *testing.T) {
	repo := newGitHubRepo(t)
	said := fmt.Sprintf("echo '%s'; echo 'gh: %s", writtenByGitHub, writtenByGitHub)
	failures := []struct {
		script string
		words  string
		kind   failure.Kind
	}{
		{said + "' >&2; exit 4", "nobody is signed in to GitHub: run gh auth login in a terminal", failure.KindRefused},
		{said + " (HTTP 401)' >&2; exit 1", "GitHub no longer takes this login: run gh auth login in a terminal", failure.KindRefused},
		{said + " (HTTP 404)' >&2; exit 1", "GitHub has no such repo that this login can read", failure.KindNotFound},
		{said + " (HTTP 503)' >&2; exit 1", "GitHub answered with an error, 503", failure.KindRefused},
		{said + "' >&2; exit 1", "GitHub could not be reached", failure.KindRefused},
		{said + "' >&2; exit 0", "GitHub's answer could not be read", failure.KindRefused},
	}
	for _, one := range failures {
		repo.refuse(one.script)
		err := repo.refusal()
		if err.Error() != one.words || failure.KindOf(err) != one.kind {
			t.Fatalf("the failure reads %q of kind %d, not %q of kind %d", err, failure.KindOf(err), one.words, one.kind)
		}
	}
}

func TestAMachineWithoutGHSaysSo(t *testing.T) {
	repo := newGitHubRepo(t)
	if err := os.Remove(repo.program()); err != nil {
		t.Fatal(err)
	}
	want := "reaching GitHub needs its gh command, which is not installed"
	if err := repo.refusal(); err.Error() != want {
		t.Fatalf("the failure reads %q, not %q", err, want)
	}
	if _, err := github.New("a-gh-that-is-on-no-path").OpenedSince("o/r", github.OpenedIssue, nil); err == nil || err.Error() != want {
		t.Fatalf("the failure reads %v, not %q", err, want)
	}
}

func TestARepoIsAnOwnerAndANameAndNothingElse(t *testing.T) {
	for _, repo := range []string{"acme/site", "a-b_c/d.e-f_g", "A1/2"} {
		if !github.IsRepo(repo) {
			t.Fatalf("%q should be a repo", repo)
		}
	}
	for _, repo := range []string{"", "acme", "acme/", "/site", "acme/site/pulls", "acme/..", "acme/.", "ac.me/site", "acme/si te", "acme/site?x=1", "acmé/site"} {
		if github.IsRepo(repo) {
			t.Fatalf("%q should not be a repo", repo)
		}
	}
}
