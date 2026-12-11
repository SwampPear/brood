package worktree_test

import (
	. "github.com/SwampPear/brood/backend/internal/worktree"

	"errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SwampPear/brood/backend/internal/utils/apperr"
)

func write(t *testing.T, path, body string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func asleepOf(repo Repo, branch string) string {
	return filepath.Join(repo.Project, ".brood", "asleep", repo.Name, url.PathEscape(branch))
}

func branchNamed(t *testing.T, repo Repo, name string) Branch {
	t.Helper()
	branches, err := List(repo)
	if err != nil {
		t.Fatal(err)
	}
	index := slices.IndexFunc(branches, func(branch Branch) bool { return branch.Name == name })
	if index < 0 {
		t.Fatalf("%s is not listed: %v", name, names(branches))
	}
	return branches[index]
}

// sleepyRepo is a repo with a branch feat checked out and committed to but not pushed, ignoring .env, node_modules and big.
func sleepyRepo(t *testing.T) (Repo, string) {
	t.Helper()
	repo := repoWithRemote(t)
	if _, err := Create(repo, "main", "feat"); err != nil {
		t.Fatal(err)
	}
	checkout := worktreeOf(repo, "feat")
	write(t, filepath.Join(checkout, ".gitignore"), ".env\nnode_modules/\nbig\n", 0o644)
	gitIn(t, checkout, "add", ".gitignore")
	gitIn(t, checkout, "commit", "-m", "ignore")
	return repo, checkout
}

func TestASleepingWorktreeKeepsItsBranchAndItsIgnoredFilesAndWakesWithThem(t *testing.T) {
	repo, checkout := sleepyRepo(t)
	write(t, filepath.Join(checkout, ".env"), "TOKEN=1\n", 0o600)
	if err := os.Symlink(".env", filepath.Join(checkout, "env-link")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(checkout, ".gitignore"), ".env\nenv-link\nnode_modules/\nbig\n", 0o644)
	gitIn(t, checkout, "commit", "-am", "ignore the link")
	commit := gitIn(t, checkout, "rev-parse", "HEAD")
	write(t, filepath.Join(checkout, "node_modules", "left", "index.js"), "x", 0o644)

	slept, err := PutToSleep(repo, "feat", nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if slept.Branch != "feat" || slept.FreedBytes == 0 {
		t.Errorf("got %+v", slept)
	}
	if exists(checkout) {
		t.Error("the checkout should be off disk")
	}
	if got := gitIn(t, local(repo), "rev-parse", "feat"); got != commit {
		t.Errorf("the branch should keep its unpushed commit, %s, and is at %s", commit, got)
	}
	if exists(filepath.Join(asleepOf(repo, "feat"), "files", "node_modules")) {
		t.Error("node_modules is rebuilt, not set aside")
	}
	asleep := branchNamed(t, repo, "feat")
	if !asleep.Asleep || asleep.SleptAt == nil || asleep.CheckedOut || asleep.Gone || !slices.Equal(asleep.SetAside, []string{".env", "env-link"}) {
		t.Errorf("the branch should be listed asleep with its files set aside: %+v", asleep)
	}

	branch, err := Open(repo, "feat")
	if err != nil {
		t.Fatal(err)
	}
	left, err := Wake(repo, "feat", filepath.Join(repo.Project, branch.Folder))
	if err != nil || len(left) != 0 {
		t.Fatalf("every file should go back: %v %v", left, err)
	}
	info, err := os.Lstat(filepath.Join(checkout, ".env"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf(".env should come back as it was, 0600: %v %v", info, err)
	}
	if link, err := os.Readlink(filepath.Join(checkout, "env-link")); err != nil || link != ".env" {
		t.Errorf("the link should come back a link: %q %v", link, err)
	}
	if exists(asleepOf(repo, "feat")) {
		t.Error("nothing should be left set aside")
	}
	if woken := branchNamed(t, repo, "feat"); woken.Asleep || !woken.CheckedOut || woken.SetAside != nil {
		t.Errorf("the branch should be awake: %+v", woken)
	}
}

func TestAWorktreeThatCannotSleepSaysWhy(t *testing.T) {
	repo, checkout := sleepyRepo(t)
	cases := []struct {
		name    string
		prepare func()
		undo    func()
		busy    []string
		blocker string
	}{
		{"a modified file", func() { write(t, filepath.Join(checkout, ".gitignore"), "changed\n", 0o644) }, func() { gitIn(t, checkout, "checkout", ".gitignore") }, nil, "has changes not in a commit"},
		{"an untracked file", func() { write(t, filepath.Join(checkout, "notes.md"), "x", 0o644) }, func() { os.Remove(filepath.Join(checkout, "notes.md")) }, nil, "has changes not in a commit"},
		{"a terminal in it", func() {}, func() {}, []string{filepath.Join(checkout, "src")}, "has a terminal working in it"},
		{"too many ignored files", func() {
			big, _ := os.Create(filepath.Join(checkout, "big"))
			big.Truncate(SetAsideLimit + 1)
			big.Close()
		}, func() { os.Remove(filepath.Join(checkout, "big")) }, nil, "has more than 50 MB of ignored files to set aside"},
		{"a lock", func() { gitIn(t, local(repo), "worktree", "lock", checkout) }, func() { gitIn(t, local(repo), "worktree", "unlock", checkout) }, nil, "is locked"},
	}
	for _, each := range cases {
		each.prepare()
		blocker, _, err := Sleepable(repo, branchNamed(t, repo, "feat"), each.busy)
		if err != nil || blocker != each.blocker {
			t.Errorf("%s: got %q %v, want %q", each.name, blocker, err, each.blocker)
		}
		var blocked *Blocked
		if _, err := PutToSleep(repo, "feat", each.busy, time.Now()); !errors.As(err, &blocked) || blocked.Reason != each.blocker || !exists(checkout) {
			t.Errorf("%s: sleep should be refused and leave the checkout: %v", each.name, err)
		}
		each.undo()
	}
	if blocker, _, _ := Sleepable(repo, branchNamed(t, repo, "main"), nil); blocker != "is the repository itself" {
		t.Errorf("the primary should never sleep: %q", blocker)
	}
	if blocker, _, err := Sleepable(repo, branchNamed(t, repo, "feat"), []string{filepath.Join(repo.Project, ".repos")}); blocker != "" || err != nil {
		t.Errorf("after every case is undone, it should sleep: %q %v", blocker, err)
	}
}

func TestASleepGitRefusesLeavesTheWorktreeAsItWas(t *testing.T) {
	repo, checkout := sleepyRepo(t)
	withSubmodule(t, checkout)
	write(t, filepath.Join(checkout, ".env"), "TOKEN=1\n", 0o600)

	if _, err := PutToSleep(repo, "feat", nil, time.Now()); err == nil {
		t.Fatal("git refuses to remove a worktree with a submodule")
	}
	if !exists(filepath.Join(checkout, ".env")) || exists(asleepOf(repo, "feat")) {
		t.Error("the worktree should be as it was, with nothing set aside")
	}
}

func TestAFileTheWokenCheckoutAlreadyHoldsStaysSetAsideUntilDiscarded(t *testing.T) {
	repo, checkout := sleepyRepo(t)
	write(t, filepath.Join(checkout, ".env"), "TOKEN=old\n", 0o600)
	if _, err := PutToSleep(repo, "feat", nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(repo, "feat"); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(checkout, ".env"), "TOKEN=new\n", 0o600)

	left, err := Wake(repo, "feat", checkout)
	if err != nil || !slices.Equal(left, []string{".env"}) {
		t.Fatalf("the .env already there should be left set aside: %v %v", left, err)
	}
	if body, _ := os.ReadFile(filepath.Join(checkout, ".env")); string(body) != "TOKEN=new\n" {
		t.Errorf("the checkout's own file should not be written over: %q", body)
	}
	woken := branchNamed(t, repo, "feat")
	if woken.Asleep || !woken.CheckedOut || !slices.Equal(woken.SetAside, []string{".env"}) || woken.Blocked != "" {
		t.Errorf("the branch should be awake with .env still set aside: %+v", woken)
	}
	if blocker, _, _ := Sleepable(repo, woken, nil); !strings.Contains(blocker, "set aside") {
		t.Errorf("it should not sleep again over what is still set aside: %q", blocker)
	}
	if err := Discard(repo, "feat"); err != nil || exists(asleepOf(repo, "feat")) {
		t.Errorf("discarding should throw the files away: %v", err)
	}
	if err := Discard(repo, "feat"); refusal(err) != apperr.NotFound {
		t.Errorf("nothing is left to discard: %v", err)
	}
}

func TestAnAsleepBranchDeletedMeanwhileIsListedGoneWithItsFiles(t *testing.T) {
	repo, checkout := sleepyRepo(t)
	write(t, filepath.Join(checkout, ".env"), "TOKEN=1\n", 0o600)
	if _, err := PutToSleep(repo, "feat", nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	gitIn(t, local(repo), "branch", "-D", "feat")
	gone := branchNamed(t, repo, "feat")
	if !gone.Gone || !gone.Asleep || gone.CheckedOut || !slices.Equal(gone.SetAside, []string{".env"}) {
		t.Errorf("the branch should be listed gone with its .env kept: %+v", gone)
	}
}

func TestLastActivityIsTheNewestOfTheIndexHeadAndLastCommit(t *testing.T) {
	repo, checkout := sleepyRepo(t)
	monthAgo := time.Now().Add(-30 * 24 * time.Hour).Truncate(time.Second)
	t.Setenv("GIT_COMMITTER_DATE", monthAgo.Format(time.RFC3339))
	gitIn(t, checkout, "commit", "--allow-empty", "-m", "a month ago")
	gitDir := gitIn(t, checkout, "rev-parse", "--absolute-git-dir")
	for _, name := range []string{"index", "HEAD"} {
		os.Chtimes(filepath.Join(gitDir, name), monthAgo, monthAgo)
	}
	last, err := LastActivity(repo, branchNamed(t, repo, "feat"))
	if err != nil || !last.Equal(monthAgo) {
		t.Errorf("a month untouched should read a month ago: %v %v", last, err)
	}
	now := time.Now().Truncate(time.Second)
	os.Chtimes(filepath.Join(gitDir, "index"), now, now)
	if last, _ := LastActivity(repo, branchNamed(t, repo, "feat")); last.Before(now) {
		t.Errorf("a git command run in it today should count: %v", last)
	}
}

func TestRenamingARepoTakesItsSleepingWorktreesWithIt(t *testing.T) {
	repo, checkout := sleepyRepo(t)
	write(t, filepath.Join(checkout, ".env"), "TOKEN=1\n", 0o600)
	if _, err := PutToSleep(repo, "feat", nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := Rename(repo, "web"); err != nil {
		t.Fatal(err)
	}
	renamed := Repo{Project: repo.Project, Name: "web"}
	if !exists(filepath.Join(asleepOf(renamed, "feat"), "files", ".env")) || exists(asleepOf(repo, "feat")) {
		t.Error("the set-aside .env should move with the repo")
	}
	if asleep := branchNamed(t, renamed, "feat"); !asleep.Asleep {
		t.Errorf("the branch should still be asleep under the new name: %+v", asleep)
	}
}

func TestASleepGitCannotFinishKeepsTheOnlyCopiesOfWhatItAlreadyDeleted(t *testing.T) {
	repo, checkout := sleepyRepo(t)
	locked := filepath.Join(checkout, "locked")
	write(t, filepath.Join(locked, "kept.md"), "tracked\n", 0o644)
	gitIn(t, checkout, "add", "locked")
	gitIn(t, checkout, "commit", "-m", "a folder git cannot empty")
	for index := range 8 {
		write(t, filepath.Join(checkout, ".env"+string(rune('a'+index))), "TOKEN=1\n", 0o600)
	}
	write(t, filepath.Join(checkout, ".gitignore"), ".env*\nnode_modules/\nbig\n", 0o644)
	gitIn(t, checkout, "commit", "-am", "ignore every .env")
	os.Chmod(locked, 0o555)
	t.Cleanup(func() { os.Chmod(locked, 0o755) })

	_, err := PutToSleep(repo, "feat", nil, time.Now())
	if err == nil {
		t.Fatal("git cannot empty a read-only folder, so the sleep should fail")
	}
	for index := range 8 {
		name := ".env" + string(rune('a'+index))
		if !exists(filepath.Join(checkout, name)) && !exists(filepath.Join(asleepOf(repo, "feat"), "files", name)) {
			t.Errorf("%s is gone from the checkout and from what was set aside", name)
		}
	}
	if branch := branchNamed(t, repo, "feat"); !branch.CheckedOut && branch.SleepProblem == "" {
		t.Errorf("a sleep git cut short should be listed with what went wrong: %+v", branch)
	}
}

func TestEditsGitWasToldNotToWatchKeepAWorktreeAwake(t *testing.T) {
	for _, flag := range []string{"--skip-worktree", "--assume-unchanged"} {
		repo, checkout := sleepyRepo(t)
		gitIn(t, checkout, "update-index", flag, ".gitignore")
		write(t, filepath.Join(checkout, ".gitignore"), "a local edit\n", 0o644)
		if blocker, _, err := Sleepable(repo, branchNamed(t, repo, "feat"), nil); !strings.Contains(blocker, "skip-worktree") || err != nil {
			t.Errorf("%s: an edit git status cannot see should keep it awake: %q %v", flag, blocker, err)
		}
	}
}

func TestBranchesWhoseFoldersShareANameNeverShareWhatIsSetAside(t *testing.T) {
	repo, _ := sleepyRepo(t)
	if _, err := Create(repo, "main", "team/x"); err != nil {
		t.Fatal(err)
	}
	checkout := worktreeOf(repo, "team-x")
	write(t, filepath.Join(checkout, ".gitignore"), ".env\n", 0o644)
	gitIn(t, checkout, "add", ".gitignore")
	gitIn(t, checkout, "commit", "-m", "ignore")
	write(t, filepath.Join(checkout, ".env"), "x", 0o600)
	if _, err := PutToSleep(repo, "team/x", nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	gitIn(t, local(repo), "branch", "team-x", "main")
	if left, err := Wake(repo, "team-x", t.TempDir()); err != nil || left != nil {
		t.Errorf("waking team-x should find nothing of team/x's: %v %v", left, err)
	}
	if asleep := branchNamed(t, repo, "team/x"); !asleep.Asleep || !slices.Equal(asleep.SetAside, []string{".env"}) {
		t.Errorf("team/x should still be asleep with its .env: %+v", asleep)
	}
}

func TestARecordThatWillNotReadIsListedAsleepAndItsFilesStillComeBack(t *testing.T) {
	repo, checkout := sleepyRepo(t)
	write(t, filepath.Join(checkout, ".env"), "TOKEN=1\n", 0o600)
	if _, err := PutToSleep(repo, "feat", nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(asleepOf(repo, "feat"), "sleep.json"), []byte("{"), 0o600)
	if listed := branchNamed(t, repo, "feat"); !listed.Asleep || listed.SleptAt != nil || !slices.Equal(listed.SetAside, []string{".env"}) {
		t.Errorf("a record that will not read should be listed asleep with no time, with its files: %+v", listed)
	}
	if _, err := Open(repo, "feat"); err != nil {
		t.Fatal(err)
	}
	if left, err := Wake(repo, "feat", checkout); err != nil || len(left) != 0 || !exists(filepath.Join(checkout, ".env")) {
		t.Errorf("the .env should come back all the same: %v %v", left, err)
	}
}

func TestSetAsideFilesWithNoRecordBesideACheckoutAreListedAsLeftOver(t *testing.T) {
	repo, _ := sleepyRepo(t)
	write(t, filepath.Join(asleepOf(repo, "feat"), "files", ".env"), "x", 0o600)
	listed := branchNamed(t, repo, "feat")
	if listed.SleepProblem != "" || listed.Asleep || !slices.Equal(listed.SetAside, []string{".env"}) {
		t.Errorf("files with no record beside a checkout should be listed as left over: %+v", listed)
	}
	if err := Discard(repo, "feat"); err != nil || exists(asleepOf(repo, "feat")) {
		t.Errorf("they should be discardable: %v", err)
	}
}
