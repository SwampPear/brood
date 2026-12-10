package api_test

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func branchesOf(c client, root string) (map[string]map[string]any, []any) {
	answer := c.ok("GET", "/api/branches?root="+root, "")
	byName := map[string]map[string]any{}
	for _, branch := range answer["branches"].([]any) {
		byName[branch.(map[string]any)["name"].(string)] = branch.(map[string]any)
	}
	return byName, answer["open"].([]any)
}

func rootNamed(c client, root string) map[string]any {
	for _, tree := range rootsOf(c) {
		if tree["root"] == root {
			return tree
		}
	}
	return nil
}

// handbookWithRepo answers the repo's primary checkout and the folder its branches' checkouts are made in.
func handbookWithRepo(t *testing.T) (client, string, string) {
	t.Helper()
	withGitIdentity(t, identity)
	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/repos", `{"name":"api","git":"local"}`)
	project := filepath.Join(c.projectsDir, "handbook")
	return c, filepath.Join(project, ".repos", "api"), filepath.Join(project, ".brood", "worktrees", "api")
}

func TestANewBranchIsCutIntoAWorktreeShownBesideTheRepo(t *testing.T) {
	c, local, worktrees := handbookWithRepo(t)
	made := c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	branches, open := branchesOf(c, "repo:api")
	if len(made["open"].([]any)) != 1 || len(open) != 1 || open[0] != "feature" || branches["feature"]["folder"] != ".brood/worktrees/api/feature" || !exists(filepath.Join(worktrees, "feature", ".git")) || branches["main"]["primary"] != true {
		t.Errorf("a new branch should get a worktree and be open: %v %v", open, branches)
	}

	repo, feature := rootNamed(c, "repo:api"), rootNamed(c, "repo:api:feature")
	if repo["branch"] != "main" || feature == nil || feature["branch"] != "feature" || feature["label"] != "api · feature" {
		t.Errorf("the repo and its worktree should both be in the tree: %v", rootsOf(c))
	}

	c.ok("POST", "/api/doc", `{"root":"repo:api:feature","path":"draft.md","kind":"file"}`)
	if !exists(filepath.Join(worktrees, "feature", "draft.md")) || exists(filepath.Join(local, "draft.md")) {
		t.Errorf("a document in the worktree's root should land in the worktree")
	}
	if rootNamed(c, "repo:api:feature")["changes"].(map[string]any)["draft.md"] != "added" {
		t.Errorf("the worktree's tree should carry its own changes")
	}

	gitIn(t, filepath.Join(worktrees, "feature"), "commit", "--allow-empty", "-m", "only on feature")
	c.ok("POST", "/api/branches", `{"root":"repo:api:feature","name":"child"}`)
	if gitIn(t, filepath.Join(worktrees, "child"), "rev-parse", "HEAD") != gitIn(t, local, "rev-parse", "main") {
		t.Errorf("a branch asked for from a worktree's root should still be cut from the default branch")
	}
}

func TestOpeningABranchShowsItsWorktreeOnceAndThePrimaryIsAlwaysShown(t *testing.T) {
	c, local, _ := handbookWithRepo(t)
	gitIn(t, local, "branch", "idle")
	c.ok("POST", "/api/branches/open", `{"root":"repo:api","name":"idle"}`)
	c.ok("POST", "/api/branches/open", `{"root":"repo:api","name":"idle"}`)
	if _, open := branchesOf(c, "repo:api"); len(open) != 1 || open[0] != "idle" {
		t.Errorf("a branch opened twice should be shown once: %v", open)
	}
	c.ok("POST", "/api/branches/open", `{"root":"repo:api","name":"main"}`)
	if _, open := branchesOf(c, "repo:api"); len(open) != 1 || len(rootsOf(c)) != 3 {
		t.Errorf("the primary branch is the repo itself, never a second row: %v", rootsOf(c))
	}
}

func TestAWorktreeMadeInATerminalShowsWhereverItWasMadeAfterThoseOpenedHere(t *testing.T) {
	c, local, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	gitIn(t, local, "worktree", "add", "-b", "by-agent", filepath.Join(worktrees, "by-agent"))
	gitIn(t, local, "worktree", "add", "-b", "afar", filepath.Join(t.TempDir(), "afar"))

	if _, open := branchesOf(c, "repo:api"); len(open) != 3 || open[0] != "feature" {
		t.Errorf("every worktree should show, those opened here first: %v", open)
	}
	for _, root := range []string{"repo:api:by-agent", "repo:api:afar"} {
		if rootNamed(c, root) == nil {
			t.Errorf("%s should show in the tree", root)
		}
	}
	c.ok("GET", "/api/doc?project=handbook&root=repo:api:afar&path=README.md", "")
}

func TestAWorktreeThatCannotBeReadIsLeftOutAndTheRestOfTheTreeLoads(t *testing.T) {
	c, local, _ := handbookWithRepo(t)
	shut := filepath.Join(t.TempDir(), "shut")
	gitIn(t, local, "worktree", "add", "-b", "shut", shut)
	os.Chmod(shut, 0o100)
	t.Cleanup(func() { os.Chmod(shut, 0o755) })

	if rootNamed(c, "repo:api:shut") != nil || rootNamed(c, "repo:api") == nil {
		t.Errorf("a worktree that cannot be read should be left out, and its repo should still load")
	}
}

func TestAWorktreeMadeOutsideTheProjectIsNotDeletedAndStaysInTheTree(t *testing.T) {
	c, local, _ := handbookWithRepo(t)
	afar := filepath.Join(t.TempDir(), "afar")
	gitIn(t, local, "worktree", "add", "-b", "afar", afar)

	c.refused("DELETE", "/api/branches?root=repo:api&name=afar", "", http.StatusBadRequest)
	if !exists(afar) || rootNamed(c, "repo:api:afar") == nil {
		t.Errorf("a worktree made outside the project should stay on disk and in the tree")
	}
}

func TestClosingAWorktreeTakesItOffDiskAndOutOfTheTree(t *testing.T) {
	c, local, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	c.ok("POST", "/api/doc", `{"root":"repo:api:feature","path":"draft.md","kind":"file"}`)
	c.refused("DELETE", "/api/branches?root=repo:api&name=feature", "", http.StatusBadRequest)
	if rootNamed(c, "repo:api:feature") == nil {
		t.Errorf("a worktree git will not remove should stay open")
	}

	c.ok("DELETE", "/api/doc?root=repo:api:feature&path=draft.md", "")
	closed := c.ok("DELETE", "/api/branches?root=repo:api&name=feature", "")
	if len(closed["open"].([]any)) != 0 || exists(filepath.Join(worktrees, "feature")) || rootNamed(c, "repo:api:feature") != nil {
		t.Errorf("closing should remove the worktree and its row: %v", closed)
	}
	if gitIn(t, local, "branch", "--list", "feature") == "" {
		t.Errorf("the branch should stay")
	}
	c.refused("GET", "/api/doc?project=handbook&root=repo:api:feature&path=README.md", "", http.StatusNotFound)
	c.refused("DELETE", "/api/branches?root=repo:api&name=main", "", http.StatusBadRequest)
}

func TestAWorktreeRemovedFromATerminalLeavesTheTree(t *testing.T) {
	c, local, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	gitIn(t, local, "worktree", "remove", filepath.Join(worktrees, "feature"))
	if rootNamed(c, "repo:api:feature") != nil {
		t.Errorf("got %v", rootsOf(c))
	}
	if _, open := branchesOf(c, "repo:api"); len(open) != 0 {
		t.Errorf("got %v", open)
	}
}

func TestARenamedProjectKeepsItsWorktreesOpen(t *testing.T) {
	c, _, _ := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	c.ok("PUT", "/api/repos/default-branch", `{"name":"api","branch":"feature"}`)
	c.ok("PUT", "/api/projects", `{"from":"handbook","to":"manual"}`)

	project := filepath.Join(c.projectsDir, "manual")
	for _, checkout := range []string{filepath.Join(".repos", "api"), filepath.Join(".brood", "worktrees", "api", "feature")} {
		gitIn(t, filepath.Join(project, checkout), "status")
	}
	if _, open := branchesOf(c, "repo:api"); len(open) != 1 || rootNamed(c, "repo:api:feature") == nil {
		t.Errorf("the open worktree should follow the rename: %v", open)
	}
	if details := c.ok("GET", "/api/repos/details?name=api", ""); details["defaultBranch"] != "feature" {
		t.Errorf("the default branch should follow the rename: %v", details)
	}
	c.ok("DELETE", "/api/projects?name=manual", "")
	if config := c.ok("GET", "/api/config", ""); config["project"] != nil {
		t.Errorf("got %v", config)
	}
}

func TestARenamedProjectWhoseWorktreeFolderIsGoneStillMovesWithItsSettings(t *testing.T) {
	c, _, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"gone"}`)
	c.ok("PUT", "/api/repos/default-branch", `{"name":"api","branch":"feature"}`)
	if err := os.RemoveAll(filepath.Join(worktrees, "gone")); err != nil {
		t.Fatal(err)
	}

	if renamed := c.ok("PUT", "/api/projects", `{"from":"handbook","to":"manual"}`); renamed["project"] != "manual" {
		t.Errorf("the project should stay open under its new name: %v", renamed)
	}
	moved := filepath.Join(c.projectsDir, "manual", ".brood", "worktrees", "api", "feature")
	if branch := gitIn(t, moved, "branch", "--show-current"); branch != "feature" {
		t.Errorf("the worktree still on disk should still be a checkout: %q", branch)
	}
	if details := c.ok("GET", "/api/repos/details?name=api", ""); details["defaultBranch"] != "feature" {
		t.Errorf("the repo's settings should follow the rename: %v", details)
	}
}

func TestARenamedProjectGitCannotFollowIsPutBackWhereItWas(t *testing.T) {
	c, _, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	if err := os.WriteFile(filepath.Join(worktrees, "feature", ".git"), []byte("gitdir: /nowhere\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	c.refused("PUT", "/api/projects", `{"from":"handbook","to":"manual"}`, http.StatusBadRequest)
	if !exists(filepath.Join(c.projectsDir, "handbook", ".repos", "api", ".git")) || exists(filepath.Join(c.projectsDir, "manual")) {
		t.Errorf("the project's folder should be back where it was")
	}
	if config := c.ok("GET", "/api/config", ""); config["project"] != "handbook" {
		t.Errorf("the project should still be open under its old name: %v", config)
	}
}

func TestARenamedProjectKeepsAWorktreeOutsideItThatLostItsCheckoutFile(t *testing.T) {
	c, local, _ := handbookWithRepo(t)
	outside := filepath.Join(t.TempDir(), "outside")
	gitIn(t, local, "worktree", "add", "-q", "-b", "outside", outside)
	if err := os.Remove(filepath.Join(outside, ".git")); err != nil {
		t.Fatal(err)
	}

	if renamed := c.ok("PUT", "/api/projects", `{"from":"handbook","to":"manual"}`); renamed["project"] != "manual" {
		t.Errorf("the rename should not trip over a worktree it never moves: %v", renamed)
	}
}

func TestDeletingARepoTakesItsWorktrees(t *testing.T) {
	c, _, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	c.ok("DELETE", "/api/repos?name=api", "")
	if exists(worktrees) {
		t.Errorf("the repo's worktrees should go with it")
	}
}

func TestAPlainFolderRepoHasNoBranches(t *testing.T) {
	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/repos", `{"name":"docs"}`)
	c.refused("GET", "/api/branches?root=repo:docs", "", http.StatusBadRequest)
	c.refused("GET", "/api/branches?root=project", "", http.StatusBadRequest)
}

func TestTheDefaultBranchsCheckoutLeadsItsRepoInTheTreeAndAloneGoesByTheRepoName(t *testing.T) {
	c, local, _ := handbookWithRepo(t)
	gitIn(t, local, "switch", "-c", "work")
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	c.ok("POST", "/api/branches/open", `{"root":"repo:api","name":"main"}`)
	if order, labels := rootOrder(c); !slices.Equal(order, []string{"project", "repo:api:main", "repo:api", "repo:api:feature"}) || !slices.Equal(labels, []string{"", "api", "api · work", "api · feature"}) {
		t.Errorf("main, the default with no origin, should lead as api: %v %v", order, labels)
	}

	gitIn(t, local, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/feature")
	if order, labels := rootOrder(c); !slices.Equal(order, []string{"project", "repo:api:feature", "repo:api", "repo:api:main"}) || !slices.Equal(labels, []string{"", "api", "api · work", "api · main"}) {
		t.Errorf("the branch origin's HEAD names should lead as api: %v %v", order, labels)
	}
}

func rootOrder(c client) (order, labels []string) {
	for _, tree := range rootsOf(c) {
		label, _ := tree["label"].(string)
		order = append(order, tree["root"].(string))
		labels = append(labels, label)
	}
	return order, labels
}

func TestRenamingARepoMovesItsCheckoutAndItsWorktreesAndKeepsThemOpen(t *testing.T) {
	c, local, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	c.ok("POST", "/api/repos", `{"name":"web"}`)
	c.refused("PUT", "/api/repos", `{"from":"api","to":"web"}`, http.StatusConflict)
	c.refused("PUT", "/api/repos", `{"from":"api","to":".hidden"}`, http.StatusBadRequest)

	c.ok("PUT", "/api/repos", `{"from":"api","to":"service"}`)
	project := filepath.Dir(filepath.Dir(local))
	moved := filepath.Join(project, ".repos", "service")
	if exists(local) || exists(worktrees) || !exists(filepath.Join(moved, "README.md")) {
		t.Errorf("the repo and its worktrees should be under the new name")
	}
	if branch := gitIn(t, filepath.Join(project, ".brood", "worktrees", "service", "feature"), "branch", "--show-current"); branch != "feature" {
		t.Errorf("the worktree should still be on its branch: %q", branch)
	}
	branches, open := branchesOf(c, "repo:service")
	if len(open) != 1 || branches["feature"]["prunable"] != false || branches["feature"]["folder"] != ".brood/worktrees/service/feature" {
		t.Errorf("the worktree should stay open and whole: %v %v", open, branches)
	}
	if rootNamed(c, "repo:service:feature") == nil || rootNamed(c, "repo:api") != nil {
		t.Errorf("the tree should carry the new name")
	}
}

func TestARepoTellsItsOriginAndDefaultBranch(t *testing.T) {
	c, local, _ := handbookWithRepo(t)
	details := c.ok("GET", "/api/repos/details?name=api", "")
	if details["isRepository"] != true || details["remoteUrl"] != nil || details["defaultBranch"] != "main" {
		t.Errorf("got %v", details)
	}
	gitIn(t, local, "remote", "add", "origin", "git@example.com:you/api.git")
	if details := c.ok("GET", "/api/repos/details?name=api", ""); details["remoteUrl"] != "git@example.com:you/api.git" {
		t.Errorf("got %v", details)
	}
	c.ok("POST", "/api/repos", `{"name":"docs"}`)
	if details := c.ok("GET", "/api/repos/details?name=docs", ""); details["isRepository"] != false {
		t.Errorf("a plain folder is no repository: %v", details)
	}
	c.refused("GET", "/api/repos/details?name=missing", "", http.StatusNotFound)
}

func TestTheDefaultBranchChosenIsWhereNewBranchesAreCutAndLeadsTheRepo(t *testing.T) {
	c, local, worktrees := handbookWithRepo(t)
	gitIn(t, local, "branch", "develop")
	c.ok("POST", "/api/branches/open", `{"root":"repo:api","name":"develop"}`)
	gitIn(t, filepath.Join(worktrees, "develop"), "commit", "--allow-empty", "-m", "only on develop")
	c.refused("PUT", "/api/repos/default-branch", `{"name":"api","branch":"missing"}`, http.StatusNotFound)

	chosen := c.ok("PUT", "/api/repos/default-branch", `{"name":"api","branch":"develop"}`)
	if chosen["defaultBranch"] != "develop" {
		t.Errorf("got %v", chosen)
	}
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	if gitIn(t, filepath.Join(worktrees, "feature"), "rev-parse", "HEAD") != gitIn(t, local, "rev-parse", "develop") {
		t.Errorf("a new branch should be cut from the chosen default branch")
	}
	if roots := rootsOf(c); roots[1]["root"] != "repo:api:develop" || roots[1]["label"] != "api" || roots[2]["label"] != "api · main" {
		t.Errorf("the default branch's checkout should lead the repo by its name: %v", roots)
	}

	c.ok("PUT", "/api/repos", `{"from":"api","to":"service"}`)
	if details := c.ok("GET", "/api/repos/details?name=service", ""); details["defaultBranch"] != "develop" {
		t.Errorf("the choice should follow a renamed repo: %v", details)
	}
	if reset := c.ok("PUT", "/api/repos/default-branch", `{"name":"service","branch":""}`); reset["defaultBranch"] != "main" {
		t.Errorf("an empty choice should go back to origin's, or main: %v", reset)
	}
}
