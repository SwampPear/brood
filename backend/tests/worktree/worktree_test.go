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

// repoWithRemote is .repos/<repo> holding local, a clone of a bare remote that also has a branch nobody has checked out.
func repoWithRemote(t *testing.T) string {
	t.Helper()
	root, _ := filepath.EvalSymlinks(t.TempDir())
	remote := filepath.Join(root, "remote.git")
	gitIn(t, root, "init", "--bare", "-b", "main", remote)
	seed := filepath.Join(root, "seed")
	gitIn(t, root, "clone", remote, seed)
	gitIn(t, seed, "commit", "--allow-empty", "-m", "start")
	gitIn(t, seed, "push", "origin", "HEAD:main")
	gitIn(t, seed, "push", "origin", "HEAD:only-on-origin")
	repoDir := filepath.Join(root, "project", ".repos", "api")
	os.MkdirAll(repoDir, 0o755)
	gitIn(t, repoDir, "clone", remote, "local")
	return repoDir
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

func TestABranchIsCutIntoAFolderBesideLocal(t *testing.T) {
	repoDir := repoWithRemote(t)
	branch, err := Create(repoDir, filepath.Join(repoDir, "local"), "feat/login")
	if err != nil {
		t.Fatal(err)
	}
	if branch.Folder != "feat-login" || !branch.CheckedOut || branch.Primary || branch.Outside {
		t.Errorf("got %+v", branch)
	}
	if got := gitIn(t, filepath.Join(repoDir, "feat-login"), "branch", "--show-current"); got != "feat/login" {
		t.Errorf("the checkout is on %q", got)
	}
	if _, err := Create(repoDir, filepath.Join(repoDir, "local"), "feat/login"); refusal(err) != apperr.Taken {
		t.Errorf("a branch made twice should be taken: %v", err)
	}
	if _, err := Create(repoDir, filepath.Join(repoDir, "local"), "bad..name"); refusal(err) != apperr.Invalid {
		t.Errorf("a name git refuses should be refused: %v", err)
	}
}

func TestListPutsCheckoutsFirstThenBranchesWithNone(t *testing.T) {
	repoDir := repoWithRemote(t)
	Create(repoDir, filepath.Join(repoDir, "local"), "feature")
	gitIn(t, filepath.Join(repoDir, "local"), "branch", "idle")
	branches, err := List(repoDir)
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
	repoDir := repoWithRemote(t)
	opened, err := Open(repoDir, "main")
	if err != nil || !opened.Primary {
		t.Errorf("got %+v, %v", opened, err)
	}
}

func TestOpeningABranchOnlyOnOriginMakesATrackingCheckout(t *testing.T) {
	repoDir := repoWithRemote(t)
	opened, err := Open(repoDir, "only-on-origin")
	if err != nil {
		t.Fatal(err)
	}
	if opened.Folder != "only-on-origin" {
		t.Errorf("got %+v", opened)
	}
	if upstream := gitIn(t, filepath.Join(repoDir, "only-on-origin"), "rev-parse", "--abbrev-ref", "@{upstream}"); upstream != "origin/only-on-origin" {
		t.Errorf("the new branch should track origin: %q", upstream)
	}
}

func TestRemovingKeepsTheBranchAndRefusesWhatGitOrBroodShouldNotTake(t *testing.T) {
	repoDir := repoWithRemote(t)
	Create(repoDir, filepath.Join(repoDir, "local"), "feature")
	os.WriteFile(filepath.Join(repoDir, "feature", "draft.md"), []byte("draft"), 0o644)
	if _, err := Remove(repoDir, "feature"); refusal(err) != apperr.Invalid || !strings.Contains(err.Error(), "untracked") {
		t.Errorf("a checkout with changes should be refused in git's words: %v", err)
	}
	os.Remove(filepath.Join(repoDir, "feature", "draft.md"))
	if _, err := Remove(repoDir, "feature"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(repoDir, "feature")); !os.IsNotExist(err) {
		t.Errorf("the folder should be gone")
	}
	if branch := gitIn(t, filepath.Join(repoDir, "local"), "branch", "--list", "feature"); branch == "" {
		t.Errorf("the branch should stay")
	}
	if _, err := Remove(repoDir, "main"); refusal(err) != apperr.Invalid {
		t.Errorf("local should never be removed: %v", err)
	}
	if _, err := Remove(repoDir, "nothing"); refusal(err) != apperr.NotFound {
		t.Errorf("got %v", err)
	}
}

func TestAWorktreeMadeElsewhereIsListedButNotRemoved(t *testing.T) {
	repoDir := repoWithRemote(t)
	elsewhere := filepath.Join(filepath.Dir(filepath.Dir(filepath.Dir(repoDir))), "elsewhere")
	gitIn(t, filepath.Join(repoDir, "local"), "worktree", "add", "-b", "far", elsewhere)
	found, exists, err := Find(repoDir, "far")
	if err != nil || !exists || !found.Outside || found.Folder != elsewhere {
		t.Errorf("got %+v, %v", found, err)
	}
	if _, err := Remove(repoDir, "far"); refusal(err) != apperr.Invalid {
		t.Errorf("got %v", err)
	}
}

func TestACheckoutDeletedByHandIsPrunedAndCanBeOpenedAgain(t *testing.T) {
	repoDir := repoWithRemote(t)
	Create(repoDir, filepath.Join(repoDir, "local"), "feature")
	os.RemoveAll(filepath.Join(repoDir, "feature"))
	found, _, _ := Find(repoDir, "feature")
	if !found.Prunable {
		t.Errorf("got %+v", found)
	}
	reopened, err := Open(repoDir, "feature")
	if err != nil || reopened.Prunable {
		t.Errorf("got %+v, %v", reopened, err)
	}
	if _, err := os.Stat(filepath.Join(repoDir, "feature", ".git")); err != nil {
		t.Errorf("the checkout should be back: %v", err)
	}
}

func TestADetachedCheckoutIsNamedByItsFolder(t *testing.T) {
	repoDir := repoWithRemote(t)
	gitIn(t, filepath.Join(repoDir, "local"), "worktree", "add", "--detach", filepath.Join(repoDir, "look"))
	found, exists, _ := Find(repoDir, "look")
	if !exists || !found.Detached || found.Folder != "look" {
		t.Errorf("got %+v", found)
	}
}
