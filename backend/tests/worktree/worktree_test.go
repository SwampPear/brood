package worktree_test

import (
	. "github.com/SwampPear/brood/backend/internal/worktree"

	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/SwampPear/brood/backend/internal/apperr"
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

// oldLayout is a repo kept the way brood kept them before: its primary checkout in .repos/api/local, a branch checked out beside it, and one already in .brood.
func oldLayout(t *testing.T) Repo {
	t.Helper()
	root, _ := filepath.EvalSymlinks(t.TempDir())
	repo := Repo{Project: filepath.Join(root, "project"), Name: "api"}
	old := filepath.Join(local(repo), "local")
	os.MkdirAll(old, 0o755)
	gitIn(t, old, "init", "-q", "-b", "main")
	gitIn(t, old, "commit", "--allow-empty", "-m", "start")
	gitIn(t, old, "worktree", "add", "-b", "beside", filepath.Join(local(repo), "beside"))
	gitIn(t, old, "worktree", "add", "-b", "moved", worktreeOf(repo, "moved"))
	return repo
}

func TestARepoKeptInLocalIsMovedUpAndItsCheckoutsBesideIntoDotBrood(t *testing.T) {
	repo := oldLayout(t)
	if err := Flatten(repo.Project); err != nil {
		t.Fatal(err)
	}
	if got := gitIn(t, local(repo), "branch", "--show-current"); got != "main" {
		t.Errorf("the primary checkout should be .repos/api, on main: %q", got)
	}
	if _, err := os.Stat(filepath.Join(local(repo), "local")); !os.IsNotExist(err) {
		t.Errorf("local should be gone")
	}
	for folder, branch := range map[string]string{"beside": "beside", "moved": "moved"} {
		if got := gitIn(t, worktreeOf(repo, folder), "branch", "--show-current"); got != branch {
			t.Errorf("%s should still be a worktree on %s: %q", folder, branch, got)
		}
	}
	branches, err := List(repo)
	if err != nil {
		t.Fatal(err)
	}
	for _, branch := range branches {
		if branch.Prunable || branch.Outside {
			t.Errorf("every checkout should be the repo's own and on disk: %+v", branch)
		}
	}
	if !slices.Equal(names(branches), []string{"main", "beside", "moved"}) {
		t.Errorf("got %v", names(branches))
	}
	if err := Flatten(repo.Project); err != nil {
		t.Errorf("a project already flattened should be left alone: %v", err)
	}
}

func TestALockedWorktreeAndAFolderGitDoesNotKnowBesideLocalAreMovedToo(t *testing.T) {
	repo := oldLayout(t)
	gitIn(t, filepath.Join(local(repo), "local"), "worktree", "lock", filepath.Join(local(repo), "beside"))
	stale := filepath.Join(local(repo), "stale")
	os.MkdirAll(stale, 0o755)
	os.WriteFile(filepath.Join(stale, ".git"), []byte("gitdir: /nowhere/.git/worktrees/stale\n"), 0o644)
	os.WriteFile(filepath.Join(stale, "notes.md"), []byte("kept"), 0o644)

	if err := Flatten(repo.Project); err != nil {
		t.Fatal(err)
	}
	if got := gitIn(t, worktreeOf(repo, "beside"), "branch", "--show-current"); got != "beside" {
		t.Errorf("the locked worktree should be moved and still on its branch: %q", got)
	}
	if body, err := os.ReadFile(filepath.Join(worktreeOf(repo, "stale"), "notes.md")); err != nil || string(body) != "kept" {
		t.Errorf("a folder git does not know should be moved as it is: %q %v", body, err)
	}
	if got := gitIn(t, local(repo), "branch", "--show-current"); got != "main" {
		t.Errorf("the primary checkout should be .repos/api: %q", got)
	}
}

func TestARepoAStoppedRunLeftInItsPassingFolderIsFinished(t *testing.T) {
	repo := oldLayout(t)
	withSubmodule(t, worktreeOf(repo, "moved"))
	old := filepath.Join(local(repo), "local")
	gitIn(t, old, "worktree", "move", filepath.Join(local(repo), "beside"), worktreeOf(repo, "beside"))
	passing := filepath.Join(repo.Project, ".repos", ".api.local")
	if err := os.Rename(old, passing); err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(local(repo))

	if err := Flatten(repo.Project); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(passing); !os.IsNotExist(err) {
		t.Errorf("the passing folder should be gone: %v", err)
	}
	assertSubmoduleWorks(t, worktreeOf(repo, "moved"))
	if got := gitIn(t, local(repo), "branch", "--show-current"); got != "main" {
		t.Errorf("the primary checkout should be .repos/api: %q", got)
	}
	if got := gitIn(t, worktreeOf(repo, "beside"), "branch", "--show-current"); got != "beside" {
		t.Errorf("its worktree should find it again: %q", got)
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

func assertSubmoduleWorks(t *testing.T, worktree string) {
	t.Helper()
	if got := gitIn(t, filepath.Join(worktree, "library"), "status", "--porcelain"); got != "" {
		t.Errorf("the submodule in %s should still be a checkout: %q", worktree, got)
	}
	if got := gitIn(t, worktree, "status", "--porcelain"); got != "" {
		t.Errorf("%s should be clean: %q", worktree, got)
	}
}

func TestWorktreesWithSubmodulesBesideLocalAndOutsideItKeepThem(t *testing.T) {
	repo := oldLayout(t)
	withSubmodule(t, filepath.Join(local(repo), "beside"))
	withSubmodule(t, worktreeOf(repo, "moved"))

	if err := Flatten(repo.Project); err != nil {
		t.Fatal(err)
	}
	if got := gitIn(t, worktreeOf(repo, "beside"), "branch", "--show-current"); got != "beside" {
		t.Errorf("the worktree should be moved and still on its branch: %q", got)
	}
	assertSubmoduleWorks(t, worktreeOf(repo, "beside"))
	assertSubmoduleWorks(t, worktreeOf(repo, "moved"))

	renamed := Repo{Project: repo.Project + "-renamed", Name: repo.Name}
	if err := os.Rename(repo.Project, renamed.Project); err != nil {
		t.Fatal(err)
	}
	if err := Relocated(repo.Project, renamed.Project); err != nil {
		t.Fatal(err)
	}
	assertSubmoduleWorks(t, worktreeOf(renamed, "beside"))
	assertSubmoduleWorks(t, worktreeOf(renamed, "moved"))
}

func TestARepoAStoppedRunLeftBeforeItsFolderWasEmptiedIsFinished(t *testing.T) {
	repo := oldLayout(t)
	old := filepath.Join(local(repo), "local")
	gitIn(t, old, "worktree", "move", filepath.Join(local(repo), "beside"), worktreeOf(repo, "beside"))
	if err := os.Rename(old, filepath.Join(repo.Project, ".repos", ".api.local")); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(local(repo), ".DS_Store"), nil, 0o644)

	if err := Flatten(repo.Project); err != nil {
		t.Fatal(err)
	}
	if got := gitIn(t, local(repo), "branch", "--show-current"); got != "main" {
		t.Errorf("the primary checkout should be .repos/api: %q", got)
	}
	if got := gitIn(t, worktreeOf(repo, "beside"), "branch", "--show-current"); got != "beside" {
		t.Errorf("its worktree should find it again: %q", got)
	}
}

func TestATakenDestinationStopsTheMoveBeforeAnythingMoves(t *testing.T) {
	repo := oldLayout(t)
	os.MkdirAll(filepath.Join(local(repo), "zzz"), 0o755)
	os.WriteFile(filepath.Join(local(repo), "zzz", ".git"), []byte("gitdir: /nowhere\n"), 0o644)
	os.MkdirAll(worktreeOf(repo, "zzz"), 0o755)

	if err := Flatten(repo.Project); err == nil {
		t.Fatal("a taken destination should stop the move")
	}
	if got := gitIn(t, filepath.Join(local(repo), "beside"), "branch", "--show-current"); got != "beside" {
		t.Errorf("beside should not have moved: %q", got)
	}
}

func TestARepoInTheNewLayoutWithAFolderNamedLocalIsLeftAlone(t *testing.T) {
	repo := repoWithRemote(t)
	os.MkdirAll(filepath.Join(local(repo), "local"), 0o755)
	if err := Flatten(repo.Project); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(local(repo), "local")); err != nil {
		t.Errorf("a repo's own folder named local should stay: %v", err)
	}
}

func TestADetachedCheckoutIsNamedByItsFolder(t *testing.T) {
	repo := repoWithRemote(t)
	gitIn(t, local(repo), "worktree", "add", "--detach", worktreeOf(repo, "look"))
	found, exists, _ := Find(repo, "look")
	if !exists || !found.Detached || found.Folder != ".brood/worktrees/api/look" {
		t.Errorf("got %+v", found)
	}
}
