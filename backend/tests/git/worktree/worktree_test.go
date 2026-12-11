package worktree_test

import (
	. "github.com/SwampPear/brood/backend/internal/git/worktree"

	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/git"
)

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-c", "user.name=Ada", "-c", "user.email=ada@example.com"}, args...)...)
	command.Dir = dir
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

// repoWithRemote is a project's repo api, its primary checkout a clone of a bare remote that also has a branch nobody has checked out.
func repoWithRemote(t *testing.T) Repo {
	t.Helper()
	root, _ := filepath.EvalSymlinks(t.TempDir())
	remote := filepath.Join(root, "remote.git")
	gitIn(t, root, "init", "--bare", "-b", "main", remote)
	seed := filepath.Join(root, "seed")
	gitIn(t, root, "clone", remote, seed)
	gitIn(t, seed, "commit", "--allow-empty", "-m", "start")
	gitIn(t, seed, "push", "origin", "HEAD:main")
	gitIn(t, seed, "push", "origin", "HEAD:only-on-origin")
	repo := Repo{Project: filepath.Join(root, "project"), Name: "api"}
	os.MkdirAll(filepath.Join(repo.Project, ".repos"), 0o755)
	gitIn(t, root, "clone", remote, local(repo))
	return repo
}

func local(repo Repo) string { return filepath.Join(repo.Project, ".repos", repo.Name) }

func worktreeOf(repo Repo, folder string) string {
	return filepath.Join(repo.Project, ".brood", "worktrees", repo.Name, folder)
}

func names(branches []Branch) []string {
	listed := []string{}
	for _, branch := range branches {
		listed = append(listed, branch.Name)
	}
	return listed
}

func refusal(err error) apperr.Kind {
	var refused *apperr.Error
	if !errors.As(err, &refused) {
		return -1
	}
	return refused.Kind
}

func TestABranchIsCutIntoTheProjectsWorktreesFolder(t *testing.T) {
	repo := repoWithRemote(t)
	branch, err := Create(repo, "main", "feat/login")
	if err != nil {
		t.Fatal(err)
	}
	if branch.Folder != ".brood/worktrees/api/feat-login" || !branch.CheckedOut || branch.Primary || branch.Outside {
		t.Errorf("got %+v", branch)
	}
	if got := gitIn(t, worktreeOf(repo, "feat-login"), "branch", "--show-current"); got != "feat/login" {
		t.Errorf("the checkout is on %q", got)
	}
	if _, err := Create(repo, "main", "feat/login"); refusal(err) != apperr.Taken {
		t.Errorf("a branch made twice should be taken: %v", err)
	}
	if _, err := Create(repo, "main", "bad..name"); refusal(err) != apperr.Invalid {
		t.Errorf("a name git refuses should be refused: %v", err)
	}
}

func TestListPutsCheckoutsFirstThenBranchesWithNone(t *testing.T) {
	repo := repoWithRemote(t)
	Create(repo, "main", "feature")
	gitIn(t, local(repo), "branch", "idle")
	branches, err := List(repo)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(branches); !slices.Equal(got, []string{"main", "feature", "idle", "only-on-origin"}) {
		t.Errorf("got %v", got)
	}
	if !branches[0].Primary || branches[2].CheckedOut || branches[2].RemoteOnly || !branches[3].RemoteOnly {
		t.Errorf("got %+v", branches)
	}
}

func TestOpeningABranchWithACheckoutGivesThatCheckout(t *testing.T) {
	repo := repoWithRemote(t)
	opened, err := Open(repo, "main")
	if err != nil || !opened.Primary {
		t.Errorf("got %+v, %v", opened, err)
	}
}

func TestOpeningABranchOnlyOnOriginMakesATrackingCheckout(t *testing.T) {
	repo := repoWithRemote(t)
	opened, err := Open(repo, "only-on-origin")
	if err != nil {
		t.Fatal(err)
	}
	if opened.Folder != ".brood/worktrees/api/only-on-origin" {
		t.Errorf("got %+v", opened)
	}
	if upstream := gitIn(t, worktreeOf(repo, "only-on-origin"), "rev-parse", "--abbrev-ref", "@{upstream}"); upstream != "origin/only-on-origin" {
		t.Errorf("the new branch should track origin: %q", upstream)
	}
}

func TestRemovingKeepsTheBranchAndRefusesWhatGitOrBroodShouldNotTake(t *testing.T) {
	repo := repoWithRemote(t)
	Create(repo, "main", "feature")
	os.WriteFile(filepath.Join(worktreeOf(repo, "feature"), "draft.md"), []byte("draft"), 0o644)
	if _, err := Remove(repo, "feature"); refusal(err) != apperr.Invalid || !strings.Contains(err.Error(), "untracked") {
		t.Errorf("a checkout with changes should be refused in git's words: %v", err)
	}
	os.Remove(filepath.Join(worktreeOf(repo, "feature"), "draft.md"))
	if _, err := Remove(repo, "feature"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(worktreeOf(repo, "feature")); !os.IsNotExist(err) {
		t.Errorf("the folder should be gone")
	}
	if branch := gitIn(t, local(repo), "branch", "--list", "feature"); branch == "" {
		t.Errorf("the branch should stay")
	}
	if _, err := Remove(repo, "main"); refusal(err) != apperr.Invalid {
		t.Errorf("the primary checkout should never be removed: %v", err)
	}
	if _, err := Remove(repo, "nothing"); refusal(err) != apperr.NotFound {
		t.Errorf("got %v", err)
	}
}

func TestAWorktreeMadeElsewhereIsListedButNotRemoved(t *testing.T) {
	repo := repoWithRemote(t)
	elsewhere := filepath.Join(filepath.Dir(repo.Project), "elsewhere")
	gitIn(t, local(repo), "worktree", "add", "-b", "far", elsewhere)
	found, exists, err := Find(repo, "far")
	if err != nil || !exists || !found.Outside || found.Folder != elsewhere {
		t.Errorf("got %+v, %v", found, err)
	}
	if _, err := Remove(repo, "far"); refusal(err) != apperr.Invalid {
		t.Errorf("got %v", err)
	}
}

func TestCheckoutsAreEveryWorktreeButThePrimaryWhereverItWasMadeAndNoneGitWouldPrune(t *testing.T) {
	repo := repoWithRemote(t)
	Create(repo, "main", "feature")
	Create(repo, "main", "gone")
	os.RemoveAll(worktreeOf(repo, "gone"))
	gitIn(t, local(repo), "worktree", "add", "-b", "far", filepath.Join(filepath.Dir(repo.Project), "elsewhere"))
	checkouts, err := Checkouts(repo)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(checkouts); !slices.Equal(slices.Sorted(slices.Values(got)), []string{"far", "feature"}) {
		t.Errorf("got %v", got)
	}
}

func TestALockedCheckoutWhoseFolderIsGoneIsLeftOut(t *testing.T) {
	repo := repoWithRemote(t)
	Create(repo, "main", "feature")
	away := filepath.Join(filepath.Dir(repo.Project), "drive", "away")
	gitIn(t, local(repo), "worktree", "add", "-b", "away", away)
	gitIn(t, local(repo), "worktree", "lock", away)
	os.RemoveAll(filepath.Dir(away))
	checkouts, err := Checkouts(repo)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(checkouts); !slices.Equal(got, []string{"feature"}) {
		t.Errorf("got %v", got)
	}
}

func TestADetachedCheckoutInAFolderNamedForACheckedOutBranchIsLeftToTheBranch(t *testing.T) {
	repo := repoWithRemote(t)
	Create(repo, "main", "feature")
	gitIn(t, local(repo), "worktree", "add", "--detach", filepath.Join(filepath.Dir(repo.Project), "feature"))
	checkouts, err := Checkouts(repo)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(checkouts); !slices.Equal(got, []string{"feature"}) || checkouts[0].Detached {
		t.Errorf("got %+v", checkouts)
	}
	if found, _, _ := Find(repo, "feature"); found.Detached {
		t.Errorf("the name should reach the branch's checkout: %+v", found)
	}
}

func TestACheckoutDeletedByHandIsPrunedAndCanBeOpenedAgain(t *testing.T) {
	repo := repoWithRemote(t)
	Create(repo, "main", "feature")
	os.RemoveAll(worktreeOf(repo, "feature"))
	found, _, _ := Find(repo, "feature")
	if !found.Prunable {
		t.Errorf("got %+v", found)
	}
	reopened, err := Open(repo, "feature")
	if err != nil || reopened.Prunable {
		t.Errorf("got %+v, %v", reopened, err)
	}
	if _, err := os.Stat(filepath.Join(worktreeOf(repo, "feature"), ".git")); err != nil {
		t.Errorf("the checkout should be back: %v", err)
	}
}

func withSubmodule(t *testing.T, worktree string) {
	t.Helper()
	library := filepath.Join(t.TempDir(), "library")
	os.MkdirAll(library, 0o755)
	gitIn(t, library, "init", "-q", "-b", "main")
	gitIn(t, library, "commit", "--allow-empty", "-m", "library")
	gitIn(t, worktree, "-c", "protocol.file.allow=always", "submodule", "add", "-q", library, "library")
	gitIn(t, worktree, "commit", "-q", "-m", "library")
}

func TestADetachedCheckoutIsNamedByItsFolder(t *testing.T) {
	repo := repoWithRemote(t)
	gitIn(t, local(repo), "worktree", "add", "--detach", worktreeOf(repo, "look"))
	found, exists, _ := Find(repo, "look")
	if !exists || !found.Detached || found.Folder != ".brood/worktrees/api/look" {
		t.Errorf("got %+v", found)
	}
}

func TestParseWorktreesReadsEveryFlag(t *testing.T) {
	stdout := strings.Join([]string{
		"worktree /r/local", "HEAD abc", "branch refs/heads/main", "",
		"worktree /r/det", "HEAD abc", "detached", "locked", "",
		"worktree /r/gone", "HEAD abc", "branch refs/heads/gone", "prunable gitdir file points to non-existent location", "",
		"worktree /elsewhere/wt", "HEAD abc", "branch refs/heads/feat/x", "", "",
	}, "\x00")
	want := []git.Worktree{
		{Path: "/r/local", Branch: "main"},
		{Path: "/r/det", Detached: true, Locked: true},
		{Path: "/r/gone", Branch: "gone", Prunable: true},
		{Path: "/elsewhere/wt", Branch: "feat/x"},
	}
	if got := ParseWorktrees(stdout); !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}
