package tests

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Starts a fresh API with a handbook project open, and returns its address and the project's folder. The commits brood makes are by a name of the test's own.
func startAPIWithProject(t *testing.T) (string, string) {
	t.Helper()
	for _, name := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(name, "t")
	}
	for _, email := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(email, "t@t")
	}
	api := startAPI(t, t.TempDir())
	project := makeProject(t, ownFolder(t), "handbook")
	openProject(t, api, project)
	return api, project
}

// Asks for a repo with these fields in the project, and returns the status code and the root brood answered with. A refusal must say why.
func createRepo(t *testing.T, api, project string, fields map[string]string) (int, string) {
	t.Helper()
	fields["project"] = project
	code, answer := send(t, http.MethodPost, api+"/api/repos", jsonOf(t, fields))
	var said struct{ Root, Error string }
	if err := json.Unmarshal([]byte(answer), &said); err != nil || (code != http.StatusOK && said.Error == "") {
		t.Fatalf("making a repo answered %d %s, which does not say why", code, answer)
	}
	return code, said.Root
}

// Returns what git prints in the folder, trimmed.
func gitSays(t *testing.T, folder string, arguments ...string) string {
	t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = folder
	said, err := command.Output()
	if err != nil {
		t.Fatalf("git %v in %s failed: %v", arguments, folder, err)
	}
	return strings.TrimSpace(string(said))
}

// Returns the text of the file.
func textOf(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

// Checks a plain repo is a folder with a README and no repository.
func TestAPlainRepoIsAFolderWithAREADME(t *testing.T) {
	api, project := startAPIWithProject(t)
	code, root := createRepo(t, api, project, map[string]string{"name": "api", "git": "none"})
	if code != http.StatusOK || root != "repo:api" {
		t.Fatalf("making api answered %d %q, want 200 repo:api", code, root)
	}
	repo := filepath.Join(project, ".repos", "api")
	if readme := textOf(t, filepath.Join(repo, "README.md")); readme != "# api\n" {
		t.Fatalf("the README is %q, want the repo's name as its heading", readme)
	}
	if _, err := os.Stat(filepath.Join(repo, ".git")); !os.IsNotExist(err) {
		t.Fatalf("a plain repo has a .git: %v", err)
	}
}

// Checks a local repo is a repository on main whose one commit holds its README.
func TestALocalRepoIsARepositoryWithItsREADMECommitted(t *testing.T) {
	api, project := startAPIWithProject(t)
	if code, _ := createRepo(t, api, project, map[string]string{"name": "api", "git": "local"}); code != http.StatusOK {
		t.Fatalf("making api answered %d, want 200", code)
	}
	repo := filepath.Join(project, ".repos", "api")
	if branch := gitSays(t, repo, "branch", "--show-current"); branch != "main" {
		t.Fatalf("the repo is on %q, want main", branch)
	}
	if commits := gitSays(t, repo, "log", "--format=%s"); commits != "brood: create repo api" {
		t.Fatalf("the commits are %q, want the one that made the repo", commits)
	}
	if left := gitSays(t, repo, "status", "--porcelain"); left != "" {
		t.Fatalf("the repo has uncommitted changes: %s", left)
	}
}

// Checks a clone of a remote holds the remote's commits as they are, with no README added.
func TestARemoteRepoIsAClone(t *testing.T) {
	api, project := startAPIWithProject(t)
	remote := ownFolder(t)
	git(t, remote, "init", "--quiet", "--initial-branch=main")
	if err := os.WriteFile(filepath.Join(remote, "main.go"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, remote, "add", "main.go")
	git(t, remote, "commit", "--quiet", "--message", "first")
	if code, _ := createRepo(t, api, project, map[string]string{"name": "api", "git": "remote", "remoteUrl": " " + remote + " "}); code != http.StatusOK {
		t.Fatalf("cloning answered %d, want 200", code)
	}
	repo := filepath.Join(project, ".repos", "api")
	if commits := gitSays(t, repo, "log", "--format=%s"); commits != "first" {
		t.Fatalf("the commits are %q, want the remote's alone", commits)
	}
	if _, err := os.Stat(filepath.Join(repo, "README.md")); !os.IsNotExist(err) {
		t.Fatalf("the clone was given a README: %v", err)
	}
}

// Checks a clone of a remote with no commits is started as a local repo is, pointing at the remote.
func TestAnEmptyRemoteIsStartedWithAREADME(t *testing.T) {
	api, project := startAPIWithProject(t)
	remote := ownFolder(t)
	git(t, remote, "init", "--quiet", "--bare")
	if code, _ := createRepo(t, api, project, map[string]string{"name": "api", "git": "remote", "remoteUrl": remote}); code != http.StatusOK {
		t.Fatalf("cloning answered %d, want 200", code)
	}
	repo := filepath.Join(project, ".repos", "api")
	if commits := gitSays(t, repo, "log", "--format=%s"); commits != "brood: create repo api" {
		t.Fatalf("the commits are %q, want the one that made the repo", commits)
	}
	if origin := gitSays(t, repo, "remote", "get-url", "origin"); origin != remote {
		t.Fatalf("origin is %q, want %s", origin, remote)
	}
}

// Checks a repo that cannot be made is refused, and leaves no folder behind.
func TestARepoThatCannotBeMadeIsRefusedAndLeavesNothing(t *testing.T) {
	api, project := startAPIWithProject(t)
	gone := filepath.Join(t.TempDir(), "gone")
	refused := []struct {
		fields map[string]string
		code   int
	}{
		{map[string]string{"name": "", "git": "none"}, http.StatusBadRequest},
		{map[string]string{"name": "a/b", "git": "none"}, http.StatusBadRequest},
		{map[string]string{"name": "a:b", "git": "none"}, http.StatusBadRequest},
		{map[string]string{"name": ".api", "git": "none"}, http.StatusBadRequest},
		{map[string]string{"name": "api", "git": "svn"}, http.StatusBadRequest},
		{map[string]string{"name": "api", "git": "remote", "remoteUrl": " "}, http.StatusBadRequest},
		{map[string]string{"name": "api", "git": "remote", "remoteUrl": "--upload-pack=x"}, http.StatusBadRequest},
		{map[string]string{"name": "api", "git": "remote", "remoteUrl": gone}, http.StatusBadRequest},
		{map[string]string{"name": "site", "git": "none"}, http.StatusConflict},
	}
	for _, one := range refused {
		if code, _ := createRepo(t, api, project, one.fields); code != one.code {
			t.Fatalf("making %v answered %d, want %d", one.fields, code, one.code)
		}
	}
	found, err := os.ReadDir(filepath.Join(project, ".repos"))
	if err != nil || len(found) != 1 || found[0].Name() != "site" {
		t.Fatalf("the repos are %v (%v), want site alone", found, err)
	}
}

// Checks a repo is made only in a project brood has opened.
func TestARepoIsMadeOnlyInAProjectBroodHasOpened(t *testing.T) {
	api, _ := startAPIWithProject(t)
	unopened := makeProject(t, ownFolder(t), "notes")
	if code, _ := createRepo(t, api, unopened, map[string]string{"name": "api", "git": "none"}); code != http.StatusNotFound {
		t.Fatalf("making a repo in an unopened project answered %d, want 404", code)
	}
	if _, err := os.Stat(filepath.Join(unopened, ".repos", "api")); !os.IsNotExist(err) {
		t.Fatalf("the repo was made: %v", err)
	}
}
