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
	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/repos", `{"name":"api","git":"none"}`)

	checkout := filepath.Join(c.projectsDir, "handbook", ".repos", "api")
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
	if exists(filepath.Join(c.projectsDir, "handbook", ".repos", "api")) {
		t.Errorf("deleting a repo should take its whole folder")
	}
}

func TestTheProjectKeepsNotesOfItsOwn(t *testing.T) {
	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/doc", `{"root":"project","path":"plan.md","kind":"file"}`)
	if !exists(filepath.Join(c.projectsDir, "handbook", "plan.md")) {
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
	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/repos", `{"name":"api","git":"local"}`)

	checkout := filepath.Join(c.projectsDir, "handbook", ".repos", "api")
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
	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.refused("POST", "/api/repos", `{"name":"api","git":"local"}`, http.StatusBadRequest)
	c.refused("POST", "/api/repos", `{"name":"api","git":"sideways"}`, http.StatusBadRequest)
	c.refused("POST", "/api/repos", `{"name":"api","git":"remote"}`, http.StatusBadRequest)
	if exists(filepath.Join(c.projectsDir, "handbook", ".repos", "api")) {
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

	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	cloned := c.ok("POST", "/api/repos", repoBody(map[string]string{"name": "api", "git": "remote", "remoteUrl": filled, "branch": "trunk"}))
	if cloned["entries"].([]any)[0].(map[string]any)["name"] != "guide.md" {
		t.Errorf("the clone should hold the remote's files: %v", cloned)
	}

	c.ok("POST", "/api/repos", repoBody(map[string]string{"name": "web", "git": "remote", "remoteUrl": empty}))
	started := filepath.Join(c.projectsDir, "handbook", ".repos", "web")
	if origin := gitIn(t, started, "remote", "get-url", "origin"); origin != empty {
		t.Errorf("an empty remote should be the new repository's origin: %q", origin)
	}
	if branch := gitIn(t, started, "branch", "--show-current"); branch != "main" {
		t.Errorf("got branch %q", branch)
	}

	c.refused("POST", "/api/repos", repoBody(map[string]string{"name": "gone", "git": "remote", "remoteUrl": filepath.Join(remotes, "missing.git")}), http.StatusBadRequest)
	if exists(filepath.Join(c.projectsDir, "handbook", ".repos", "gone")) {
		t.Errorf("a remote that cannot be read should leave no folder behind")
	}
}

func TestAFolderWithoutDotReposIsRefusedAndLeftAsItIs(t *testing.T) {
	c := newClientWithProfile(t)
	folder := filepath.Join(c.projectsDir, "vault")
	os.MkdirAll(filepath.Join(folder, "api"), 0o755)
	c.refused("POST", "/api/projects/link", linkBody(folder), http.StatusBadRequest)
	if exists(filepath.Join(folder, ".brood")) || exists(filepath.Join(folder, ".repos")) {
		t.Errorf("a refused folder should be left as it is")
	}
	if config := c.ok("GET", "/api/config", ""); config["project"] != nil {
		t.Errorf("a refused folder should not be opened: %v", config)
	}
}

func TestAFolderWithDotReposIsReadFromIt(t *testing.T) {
	c := newClientWithProfile(t)
	folder := filepath.Join(c.projectsDir, "vault")
	os.MkdirAll(filepath.Join(folder, ".repos", "api"), 0o755)
	os.WriteFile(filepath.Join(folder, "plan.md"), []byte("# plan\n"), 0o644)
	c.ok("POST", "/api/projects/link", linkBody(folder))

	roots := rootsOf(c)
	if len(roots) != 2 || roots[0]["root"] != "project" || roots[1]["root"] != "repo:api" {
		t.Errorf("got %v", roots)
	}
}

func TestOpeningAFolderMovesARepoKeptInLocalUpIntoDotRepos(t *testing.T) {
	c := newClientWithProfile(t)
	folder := filepath.Join(c.projectsDir, "vault")
	os.MkdirAll(filepath.Join(folder, ".repos", "api", "local"), 0o755)
	os.WriteFile(filepath.Join(folder, ".repos", "api", "local", "README.md"), []byte("# api\n"), 0o644)
	c.ok("POST", "/api/projects/link", linkBody(folder))

	if !exists(filepath.Join(folder, ".repos", "api", "README.md")) || exists(filepath.Join(folder, ".repos", "api", "local")) {
		t.Errorf("the repo's files should be in .repos/api, and local gone")
	}
}

func TestARepoTreeCarriesGitsChangesAndLeavesIgnoredFoldersOut(t *testing.T) {
	withGitIdentity(t, identity)
	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/repos", `{"name":"api","git":"local"}`)
	checkout := filepath.Join(c.projectsDir, "handbook", ".repos", "api")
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
	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/repos", `{"name":"api"}`)
	os.MkdirAll(filepath.Join(c.projectsDir, "handbook", ".repos", "api", ".git"), 0o755)
	repo := rootsOf(c)[1]
	if repo["changes"] != nil || len(repo["entries"].([]any)) != 1 {
		t.Errorf("got %v", repo)
	}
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

	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/repos", repoBody(map[string]string{"name": "old", "git": "remote", "remoteUrl": remote}))
	if branch := gitIn(t, filepath.Join(c.projectsDir, "handbook", ".repos", "old"), "branch", "--show-current"); branch != "master" {
		t.Errorf("got %q", branch)
	}
}

func TestTheBranchARemoteIsClonedOnBecomesTheRepoDefaultBranch(t *testing.T) {
	withGitIdentity(t, identity)
	remotes := t.TempDir()
	remote := filepath.Join(remotes, "vertice.git")
	gitIn(t, remotes, "init", "--bare", "-b", "prod", remote)
	seed := filepath.Join(remotes, "seed")
	gitIn(t, remotes, "clone", remote, seed)
	gitIn(t, seed, "commit", "--allow-empty", "-m", "start")
	gitIn(t, seed, "push", "origin", "HEAD:prod", "HEAD:dev")
	gitIn(t, seed, "tag", "v1")
	gitIn(t, seed, "push", "origin", "v1")
	empty := filepath.Join(remotes, "empty.git")
	gitIn(t, remotes, "init", "--bare", empty)

	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/repos", repoBody(map[string]string{"name": "chosen", "git": "remote", "remoteUrl": remote, "branch": "dev"}))
	if details := c.ok("GET", "/api/repos/details?name=chosen", ""); details["defaultBranch"] != "dev" {
		t.Errorf("the branch cloned on should be the default: %v", details["defaultBranch"])
	}
	c.ok("POST", "/api/repos", repoBody(map[string]string{"name": "unchosen", "git": "remote", "remoteUrl": remote}))
	if details := c.ok("GET", "/api/repos/details?name=unchosen", ""); details["defaultBranch"] != "prod" {
		t.Errorf("with no branch given the default should be origin's: %v", details["defaultBranch"])
	}
	c.ok("POST", "/api/repos", repoBody(map[string]string{"name": "started", "git": "remote", "remoteUrl": empty, "branch": "dev"}))
	if details := c.ok("GET", "/api/repos/details?name=started", ""); details["defaultBranch"] != "dev" {
		t.Errorf("an empty remote started on a branch should take it as the default: %v", details["defaultBranch"])
	}
	c.ok("POST", "/api/repos", repoBody(map[string]string{"name": "tagged", "git": "remote", "remoteUrl": remote, "branch": "v1"}))
	if details := c.ok("GET", "/api/repos/details?name=tagged", ""); details["defaultBranch"] != "prod" {
		t.Errorf("a tag cloned on should leave the default to origin: %v", details["defaultBranch"])
	}
}

func TestReadingTheTreeLeavesGitsIndexAlone(t *testing.T) {
	c, checkout, _ := handbookWithRepo(t)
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
