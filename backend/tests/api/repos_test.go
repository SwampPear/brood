package api_test

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func withGitIdentity(t *testing.T, config string) {
	t.Helper()
	global := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(global, []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
}

const identity = "[user]\n\tname = Ada\n\temail = ada@example.com\n"

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = dir
	out, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func repoBody(fields map[string]string) string {
	body, _ := json.Marshal(fields)
	return string(body)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func rootsOf(c client) []map[string]any {
	roots := []map[string]any{}
	for _, root := range c.ok("GET", "/api/tree", "")["roots"].([]any) {
		roots = append(roots, root.(map[string]any))
	}
	return roots
}

func TestARepoIsMadeInDotReposAsItsPrimaryCheckout(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.ok("POST", "/api/repos", `{"name":"api","git":"none"}`)

	checkout := filepath.Join(c.home, "handbook", ".repos", "api", "local")
	if !exists(filepath.Join(checkout, "README.md")) || exists(filepath.Join(checkout, ".git")) {
		t.Errorf("a plain repo should be a README in .repos/api/local and no repository")
	}
	roots := rootsOf(c)
	if len(roots) != 2 || roots[0]["root"] != "project" || roots[0]["label"] != nil || roots[1]["root"] != "repo:api" {
		t.Errorf("the project's own tree should come first, then its repos: %v", roots)
	}
	if len(roots[0]["entries"].([]any)) != 0 {
		t.Errorf(".repos should be hidden from the project's tree: %v", roots[0])
	}
	c.ok("DELETE", "/api/repos?name=api", "")
	if exists(filepath.Join(c.home, "handbook", ".repos", "api")) {
		t.Errorf("deleting a repo should take its whole folder")
	}
}

func TestTheProjectKeepsNotesOfItsOwn(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.ok("POST", "/api/doc", `{"root":"project","path":"plan.md","kind":"file"}`)
	if !exists(filepath.Join(c.home, "handbook", "plan.md")) {
		t.Errorf("a note in the project root should land at the project's top level")
	}
	entries := rootsOf(c)[0]["entries"].([]any)
	if len(entries) != 1 || entries[0].(map[string]any)["path"] != "plan.md" {
		t.Errorf("got %v", entries)
	}
	c.refused("POST", "/api/doc", `{"root":"nowhere","path":"a.md","kind":"file"}`, http.StatusBadRequest)
}

func TestALocalRepoStartsOnMainWithOneCommit(t *testing.T) {
	withGitIdentity(t, identity)
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.ok("POST", "/api/repos", `{"name":"api","git":"local"}`)

	checkout := filepath.Join(c.home, "handbook", ".repos", "api", "local")
	if branch := gitIn(t, checkout, "branch", "--show-current"); branch != "main" {
		t.Errorf("got branch %q", branch)
	}
	if log := gitIn(t, checkout, "log", "--format=%an %s"); log != "Ada brood: create repo api" {
		t.Errorf("got log %q", log)
	}
	if status := gitIn(t, checkout, "status", "--porcelain"); status != "" {
		t.Errorf("a new repo should be clean: %q", status)
	}
}

func TestARepoWithGitNeedsAnIdentityAndLeavesNothingWhenRefused(t *testing.T) {
	withGitIdentity(t, "[user]\n\tname = Ada\n")
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.refused("POST", "/api/repos", `{"name":"api","git":"local"}`, http.StatusBadRequest)
	c.refused("POST", "/api/repos", `{"name":"api","git":"sideways"}`, http.StatusBadRequest)
	c.refused("POST", "/api/repos", `{"name":"api","git":"remote"}`, http.StatusBadRequest)
	if exists(filepath.Join(c.home, "handbook", ".repos", "api")) {
		t.Errorf("a refused repo should leave no folder behind")
	}
}

func TestARemoteIsClonedOrStartedWhenEmpty(t *testing.T) {
	withGitIdentity(t, identity)
	remotes := t.TempDir()
	filled := filepath.Join(remotes, "filled.git")
	empty := filepath.Join(remotes, "empty.git")
	gitIn(t, remotes, "init", "--bare", "-b", "trunk", filled)
	gitIn(t, remotes, "init", "--bare", empty)
	seed := filepath.Join(remotes, "seed")
	gitIn(t, remotes, "clone", filled, seed)
	os.WriteFile(filepath.Join(seed, "guide.md"), []byte("# guide\n"), 0o644)
	gitIn(t, seed, "add", "guide.md")
	gitIn(t, seed, "commit", "-m", "guide")
	gitIn(t, seed, "push", "origin", "HEAD:trunk")

	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	cloned := c.ok("POST", "/api/repos", repoBody(map[string]string{"name": "api", "git": "remote", "remoteUrl": filled, "branch": "trunk"}))
	if cloned["entries"].([]any)[0].(map[string]any)["name"] != "guide.md" {
		t.Errorf("the clone should hold the remote's files: %v", cloned)
	}

	c.ok("POST", "/api/repos", repoBody(map[string]string{"name": "web", "git": "remote", "remoteUrl": empty}))
	started := filepath.Join(c.home, "handbook", ".repos", "web", "local")
	if origin := gitIn(t, started, "remote", "get-url", "origin"); origin != empty {
		t.Errorf("an empty remote should be the new repository's origin: %q", origin)
	}
	if branch := gitIn(t, started, "branch", "--show-current"); branch != "main" {
		t.Errorf("got branch %q", branch)
	}

	c.refused("POST", "/api/repos", repoBody(map[string]string{"name": "gone", "git": "remote", "remoteUrl": filepath.Join(remotes, "missing.git")}), http.StatusBadRequest)
	if exists(filepath.Join(c.home, "handbook", ".repos", "gone")) {
		t.Errorf("a remote that cannot be read should leave no folder behind")
	}
}

func TestAHomeProjectFromBeforeReposIsLaidOutOnceAndItsWorktreesStillWork(t *testing.T) {
	withGitIdentity(t, identity)
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	project := filepath.Join(c.home, "handbook")
	os.RemoveAll(filepath.Join(project, ".repos"))
	os.MkdirAll(filepath.Join(project, "notes"), 0o755)
	web := filepath.Join(project, "web")
	os.MkdirAll(web, 0o755)
	gitIn(t, web, "init", "-b", "main")
	gitIn(t, web, "commit", "--allow-empty", "-m", "start")
	worktree := filepath.Join(t.TempDir(), "feature")
	gitIn(t, web, "worktree", "add", "-b", "feature", worktree)

	roots := rootsOf(c)
	if len(roots) != 3 || roots[1]["root"] != "repo:notes" || roots[2]["root"] != "repo:web" {
		t.Errorf("each top-level folder should be a repo: %v", roots)
	}
	if !exists(filepath.Join(project, ".repos", "web", "local", ".git")) || exists(web) {
		t.Errorf("web should have moved to .repos/web/local")
	}
	if branch := gitIn(t, worktree, "branch", "--show-current"); branch != "feature" {
		t.Errorf("the worktree should follow its repository: %q", branch)
	}
	if listed := gitIn(t, filepath.Join(project, ".repos", "web", "local"), "worktree", "list"); !strings.Contains(listed, worktree) {
		t.Errorf("the repository should still know its worktree: %q", listed)
	}

	os.MkdirAll(filepath.Join(project, "drafts"), 0o755)
	if roots := rootsOf(c); len(roots) != 3 || len(roots[0]["entries"].([]any)) != 1 {
		t.Errorf("a folder made after the move is a note folder, not a repo: %v", roots)
	}
}

func TestALinkedProjectFromBeforeReposIsReadAsItStands(t *testing.T) {
	c := newClient(t)
	folder := filepath.Join(resolved(t, t.TempDir()), "vault")
	os.MkdirAll(filepath.Join(folder, "api"), 0o755)
	c.ok("POST", "/api/projects/link", linkBody(folder))

	roots := rootsOf(c)
	if len(roots) != 1 || roots[0]["root"] != "repo:api" {
		t.Errorf("a linked project without .repos should have its folders as repos and no notes root: %v", roots)
	}
	c.refused("POST", "/api/doc", `{"root":"project","path":"a.md","kind":"file"}`, http.StatusNotFound)
	c.ok("POST", "/api/repos", `{"name":"web"}`)
	if !exists(filepath.Join(folder, "api")) || !exists(filepath.Join(folder, "web", "README.md")) || exists(filepath.Join(folder, ".repos")) {
		t.Errorf("brood should move nothing in a linked folder and make new repos beside the old")
	}
}

func TestALinkedProjectWithDotReposIsReadFromIt(t *testing.T) {
	c := newClient(t)
	folder := filepath.Join(resolved(t, t.TempDir()), "vault")
	os.MkdirAll(filepath.Join(folder, ".repos", "api", "local"), 0o755)
	os.WriteFile(filepath.Join(folder, "plan.md"), []byte("# plan\n"), 0o644)
	c.ok("POST", "/api/projects/link", linkBody(folder))

	roots := rootsOf(c)
	if len(roots) != 2 || roots[0]["root"] != "project" || roots[1]["root"] != "repo:api" {
		t.Errorf("got %v", roots)
	}
}

func TestARepoTreeCarriesGitsChangesAndLeavesIgnoredFoldersOut(t *testing.T) {
	withGitIdentity(t, identity)
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.ok("POST", "/api/repos", `{"name":"api","git":"local"}`)
	checkout := filepath.Join(c.home, "handbook", ".repos", "api", "local")
	os.WriteFile(filepath.Join(checkout, ".gitignore"), []byte("node_modules/\n.env\n"), 0o644)
	os.MkdirAll(filepath.Join(checkout, "node_modules", "left-pad"), 0o755)
	os.WriteFile(filepath.Join(checkout, ".env"), []byte("TOKEN=x\n"), 0o644)
	os.WriteFile(filepath.Join(checkout, "keys.env"), []byte("x\n"), 0o644)
	os.WriteFile(filepath.Join(checkout, "README.md"), []byte("# api, edited\n"), 0o644)

	repo := rootsOf(c)[1]
	changes := repo["changes"].(map[string]any)
	if changes["README.md"] != "modified" || changes[".gitignore"] != "added" || changes["keys.env"] != "added" || len(changes) != 3 {
		t.Errorf("got changes %v", changes)
	}
	if ignored := repo["ignored"].([]any); len(ignored) != 1 || ignored[0] != ".env" {
		t.Errorf("only an ignored file should be listed: %v", ignored)
	}
	for _, entry := range repo["entries"].([]any) {
		if entry.(map[string]any)["name"] == "node_modules" {
			t.Errorf("an ignored folder should be left out of the tree")
		}
	}

	gitIn(t, checkout, "add", "-A")
	gitIn(t, checkout, "commit", "-m", "edit")
	if repo := rootsOf(c)[1]; repo["changes"] != nil {
		t.Errorf("a clean tree should carry no changes: %v", repo["changes"])
	}
	if project := rootsOf(c)[0]; project["changes"] != nil || project["ignored"] != nil {
		t.Errorf("the project's own tree is no repository: %v", project)
	}
}

func TestABrokenRepositoryStillShowsItsFiles(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.ok("POST", "/api/repos", `{"name":"api"}`)
	os.MkdirAll(filepath.Join(c.home, "handbook", ".repos", "api", "local", ".git"), 0o755)
	repo := rootsOf(c)[1]
	if repo["changes"] != nil || len(repo["entries"].([]any)) != 1 {
		t.Errorf("got %v", repo)
	}
}

func TestLayingOutKeepsAWorktreeBesideItsRepoAndOneOfARepoElsewhere(t *testing.T) {
	withGitIdentity(t, identity)
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	project := filepath.Join(c.home, "handbook")
	api := filepath.Join(project, "api")
	os.MkdirAll(api, 0o755)
	gitIn(t, api, "init", "-b", "main")
	gitIn(t, api, "commit", "--allow-empty", "-m", "start")
	gitIn(t, api, "worktree", "add", "-b", "feature", filepath.Join(project, "api-feature"))
	os.WriteFile(filepath.Join(project, "api-feature", "staged.md"), []byte("staged"), 0o644)
	gitIn(t, filepath.Join(project, "api-feature"), "add", "staged.md")

	elsewhere := filepath.Join(resolved(t, t.TempDir()), "elsewhere")
	os.MkdirAll(elsewhere, 0o755)
	gitIn(t, elsewhere, "init", "-b", "main")
	gitIn(t, elsewhere, "commit", "--allow-empty", "-m", "start")
	gitIn(t, elsewhere, "worktree", "add", "-b", "borrowed", filepath.Join(project, "borrowed"))

	rootsOf(c)

	feature := filepath.Join(project, ".repos", "api-feature", "local")
	if status := gitIn(t, feature, "status", "--porcelain"); status != "A  staged.md" {
		t.Errorf("the worktree beside its repo should keep its staged change: %q", status)
	}
	if listed := gitIn(t, filepath.Join(project, ".repos", "api", "local"), "worktree", "list", "--porcelain"); !strings.Contains(listed, resolved(t, feature)) || strings.Contains(listed, "prunable") {
		t.Errorf("the repo should know its worktree's new folder: %q", listed)
	}
	borrowed := filepath.Join(project, ".repos", "borrowed", "local")
	if branch := gitIn(t, borrowed, "branch", "--show-current"); branch != "borrowed" {
		t.Errorf("a worktree of a repo elsewhere should still work: %q", branch)
	}
	if listed := gitIn(t, elsewhere, "worktree", "list", "--porcelain"); !strings.Contains(listed, resolved(t, borrowed)) {
		t.Errorf("the repo elsewhere should know its worktree's new folder: %q", listed)
	}
}

func TestARenameWhoseRepairGitRefusesIsStillSaved(t *testing.T) {
	c, repoDir := handbookWithRepo(t)
	os.MkdirAll(filepath.Join(repoDir, "broken"), 0o755)
	os.WriteFile(filepath.Join(repoDir, "broken", ".git"), []byte("gitdir: /nowhere/at/all\n"), 0o644)
	renamed := c.ok("PUT", "/api/projects", `{"from":"handbook","to":"manual"}`)
	if renamed["project"] != "manual" || !exists(filepath.Join(c.home, "manual", ".repos", "api", "local", ".git")) {
		t.Errorf("got %v", renamed)
	}
	gitIn(t, filepath.Join(c.home, "manual", ".repos", "api", "local"), "status")
}

func TestARemoteIsClonedOnItsOwnDefaultBranchWhenNoneIsGiven(t *testing.T) {
	withGitIdentity(t, identity)
	remotes := t.TempDir()
	remote := filepath.Join(remotes, "old.git")
	gitIn(t, remotes, "init", "--bare", "-b", "master", remote)
	seed := filepath.Join(remotes, "seed")
	gitIn(t, remotes, "clone", remote, seed)
	gitIn(t, seed, "commit", "--allow-empty", "-m", "start")
	gitIn(t, seed, "push", "origin", "HEAD:master")

	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.ok("POST", "/api/repos", repoBody(map[string]string{"name": "old", "git": "remote", "remoteUrl": remote}))
	if branch := gitIn(t, filepath.Join(c.home, "handbook", ".repos", "old", "local"), "branch", "--show-current"); branch != "master" {
		t.Errorf("got %q", branch)
	}
}

func TestReadingTheTreeLeavesGitsIndexAlone(t *testing.T) {
	c, repoDir := handbookWithRepo(t)
	checkout := filepath.Join(repoDir, "local")
	later := time.Now().Add(time.Hour)
	os.Chtimes(filepath.Join(checkout, "README.md"), later, later)
	index := filepath.Join(checkout, ".git", "index")
	before, _ := os.Stat(index)
	rootsOf(c)
	after, _ := os.Stat(index)
	if !after.ModTime().Equal(before.ModTime()) {
		t.Errorf("git status rewrote the index, which the watcher hears as a change")
	}
}
