package api_test

import (
	"net/http"
	"path/filepath"
	"testing"
)

func branchesOf(c client, root string) (map[string]map[string]any, string) {
	answer := c.ok("GET", "/api/branches?root="+root, "")
	byName := map[string]map[string]any{}
	for _, branch := range answer["branches"].([]any) {
		byName[branch.(map[string]any)["name"].(string)] = branch.(map[string]any)
	}
	return byName, answer["active"].(string)
}

// handbookWithRepo answers the repo's primary checkout and the folder its branches' checkouts are made in.
func handbookWithRepo(t *testing.T) (client, string, string) {
	t.Helper()
	withGitIdentity(t, identity)
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.ok("POST", "/api/repos", `{"name":"api","git":"local"}`)
	project := filepath.Join(c.home, "handbook")
	return c, filepath.Join(project, ".repos", "api", "local"), filepath.Join(project, ".brood", "worktrees", "api")
}

func TestABranchIsCutOpenedAndRemoved(t *testing.T) {
	c, local, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	branches, active := branchesOf(c, "repo:api")
	if active != "main" || branches["feature"]["folder"] != ".brood/worktrees/api/feature" || !exists(filepath.Join(worktrees, "feature", ".git")) || branches["main"]["primary"] != true {
		t.Errorf("cutting a branch should leave the repo where it was: %s %v", active, branches)
	}

	opened := c.ok("POST", "/api/branches/open", `{"root":"repo:api","name":"feature"}`)
	if opened["active"] != "feature" {
		t.Errorf("got %v", opened)
	}
	c.ok("POST", "/api/doc", `{"root":"repo:api","path":"draft.md","kind":"file"}`)
	if !exists(filepath.Join(worktrees, "feature", "draft.md")) || exists(filepath.Join(local, "draft.md")) {
		t.Errorf("a document should land in the open checkout")
	}
	repo := rootsOf(c)[1]
	if repo["branch"] != "feature" || repo["changes"].(map[string]any)["draft.md"] != "added" {
		t.Errorf("the tree should be the open checkout's: %v", repo)
	}

	c.refused("DELETE", "/api/branches?root=repo:api&name=feature", "", http.StatusBadRequest)
	c.ok("DELETE", "/api/doc?root=repo:api&path=draft.md", "")
	removed := c.ok("DELETE", "/api/branches?root=repo:api&name=feature", "")
	if removed["active"] != "main" || exists(filepath.Join(worktrees, "feature")) {
		t.Errorf("removing the open checkout should fall back to local: %v", removed)
	}
	if branches, _ := branchesOf(c, "repo:api"); branches["feature"]["checkedOut"] != false {
		t.Errorf("the branch should stay without a checkout: %v", branches["feature"])
	}
	c.refused("DELETE", "/api/branches?root=repo:api&name=main", "", http.StatusBadRequest)
}

func TestACheckoutRemovedFromATerminalFallsBackToLocal(t *testing.T) {
	c, local, worktrees := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	c.ok("POST", "/api/branches/open", `{"root":"repo:api","name":"feature"}`)
	gitIn(t, local, "worktree", "remove", filepath.Join(worktrees, "feature"))
	if repo := rootsOf(c)[1]; repo["branch"] != "main" {
		t.Errorf("got %v", repo)
	}
	if _, active := branchesOf(c, "repo:api"); active != "main" {
		t.Errorf("got %s", active)
	}
}

func TestARenamedProjectKeepsItsWorktreesAndWhichOneIsOpen(t *testing.T) {
	c, _, _ := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	c.ok("POST", "/api/branches/open", `{"root":"repo:api","name":"feature"}`)
	c.ok("PUT", "/api/projects", `{"from":"handbook","to":"manual"}`)

	manual := filepath.Join(c.home, "manual")
	for _, checkout := range []string{filepath.Join(".repos", "api", "local"), filepath.Join(".brood", "worktrees", "api", "feature")} {
		gitIn(t, filepath.Join(manual, checkout), "status")
	}
	if _, active := branchesOf(c, "repo:api"); active != "feature" {
		t.Errorf("the open checkout should follow the rename: %s", active)
	}
	c.ok("DELETE", "/api/projects?name=manual", "")
	if config := c.ok("GET", "/api/config", ""); config["project"] != nil {
		t.Errorf("got %v", config)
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
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.ok("POST", "/api/repos", `{"name":"docs"}`)
	c.refused("GET", "/api/branches?root=repo:docs", "", http.StatusBadRequest)
	c.refused("GET", "/api/branches?root=project", "", http.StatusBadRequest)
}
