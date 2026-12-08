package api_test

import (
	. "github.com/SwampPear/brood/backend/internal/api"

	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/watch"
)

type client struct {
	t       *testing.T
	handler http.Handler
	// projectsDir is the folder the tests make their projects in.
	projectsDir string
}

func newClient(t *testing.T) client {
	t.Helper()
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	return client{t: t, handler: Routes(app.New(store), terminal.NewShells(), watch.NewHub(), []string{"http://site.test"}, "test-token"), projectsDir: resolved(t, t.TempDir())}
}

func newProjectIn(parent, name string) string {
	body, _ := json.Marshal(map[string]string{"name": name, "parent": parent})
	return string(body)
}

func (c client) newProject(name string) string { return newProjectIn(c.projectsDir, name) }

func (c client) call(method, target, body string) (int, map[string]any) {
	c.t.Helper()
	recorder := httptest.NewRecorder()
	c.handler.ServeHTTP(recorder, httptest.NewRequest(method, "http://127.0.0.1:4242"+target, strings.NewReader(body)))
	var answer map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
		c.t.Fatalf("%s %s: %q is not an object", method, target, recorder.Body.String())
	}
	return recorder.Code, answer
}

func (c client) ok(method, target, body string) map[string]any {
	c.t.Helper()
	status, answer := c.call(method, target, body)
	if status != http.StatusOK {
		c.t.Fatalf("%s %s: %d %v", method, target, status, answer)
	}
	return answer
}

func (c client) refused(method, target, body string, want int) {
	c.t.Helper()
	status, answer := c.call(method, target, body)
	if status != want || answer["error"] == "" {
		c.t.Fatalf("%s %s: want %d with an error, got %d %v", method, target, want, status, answer)
	}
}

func TestFirstRunHasNothingOpen(t *testing.T) {
	c := newClient(t)
	config := c.ok("GET", "/api/config", "")
	if config["project"] != nil || config["profile"] != nil || len(config["recentProjects"].([]any)) != 0 {
		t.Errorf("got %v", config)
	}
	if roots := c.ok("GET", "/api/tree", "")["roots"].([]any); len(roots) != 0 {
		t.Errorf("got %v", roots)
	}
}

func TestProjectsOpenRenameAndDeleteKeepRecentsInStep(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	opened := c.ok("POST", "/api/projects", c.newProject("research"))
	if opened["project"] != "research" {
		t.Errorf("creating should open: %v", opened)
	}
	c.refused("POST", "/api/projects", c.newProject("research"), http.StatusConflict)
	c.refused("POST", "/api/projects/open", `{"name":"missing"}`, http.StatusNotFound)
	c.refused("POST", "/api/projects", c.newProject("../escape"), http.StatusBadRequest)

	renamed := c.ok("PUT", "/api/projects", `{"from":"research","to":"papers"}`)
	if renamed["project"] != "papers" || renamed["recentProjects"].([]any)[0] != "papers" {
		t.Errorf("rename should carry the open project and recents: %v", renamed)
	}
	after := c.ok("DELETE", "/api/projects?name=papers", "")
	if after["project"] != "handbook" {
		t.Errorf("deleting the open project should open the next recent one: %v", after)
	}
	if _, err := os.Stat(filepath.Join(c.projectsDir, "papers")); !os.IsNotExist(err) {
		t.Errorf("the folder should be gone: %v", err)
	}
}

func TestAProjectRemovedOutsideTheAppCanStillBeForgotten(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("gone"))
	c.ok("POST", "/api/projects", c.newProject("kept"))
	c.ok("POST", "/api/projects", c.newProject("open"))
	os.RemoveAll(filepath.Join(c.projectsDir, "gone"))
	os.RemoveAll(filepath.Join(c.projectsDir, "open"))
	c.refused("GET", "/api/tree", "", http.StatusNotFound)

	after := c.ok("DELETE", "/api/projects?name=open", "")
	if after["project"] != "kept" {
		t.Errorf("should skip the recent project that is gone too: %v", after)
	}
	c.refused("DELETE", "/api/projects?name=never", "", http.StatusNotFound)
}

func TestAProjectWhoseFolderCannotBeReadIsNotForgotten(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	if err := os.Chmod(c.projectsDir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(c.projectsDir, 0o755); err != nil {
			t.Error(err)
		}
	})
	if _, err := os.Stat(filepath.Join(c.projectsDir, "handbook")); !os.IsPermission(err) {
		os.Chmod(c.projectsDir, 0o755)
		t.Skipf("directory permissions do not prevent stat: %v", err)
	}
	status, answer := c.call("DELETE", "/api/projects?name=handbook", "")
	if status != http.StatusInternalServerError || answer["error"] == "" {
		t.Errorf("want a filesystem error, got %d %v", status, answer)
	}
	if err := os.Chmod(c.projectsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if project := c.ok("GET", "/api/config", "")["project"]; project != "handbook" {
		t.Errorf("the project should remain open: %v", project)
	}
	if !exists(filepath.Join(c.projectsDir, "handbook")) {
		t.Error("the project folder should remain on disk")
	}
}

func TestProjectsFromTheFormerProjectsFolderAreImported(t *testing.T) {
	projectsHome := resolved(t, t.TempDir())
	projectDir := filepath.Join(projectsHome, "handbook")
	if err := os.Mkdir(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(file, []byte(`{"project":"handbook","recentProjects":["handbook"],"profiles":[],"linkedProjects":[],"openWorktrees":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := config.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	workspace := app.New(store)
	if err := workspace.MigrateLegacyProjects(projectsHome); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.OpenProject("handbook"); err != nil {
		t.Fatal(err)
	}
	if opened, err := workspace.ProjectDir(); err != nil || opened != projectDir {
		t.Errorf("opened %q, %v; want %q", opened, err, projectDir)
	}
}

func TestAProjectImportedFromASymlinkedFolderOpensFromItsRealPath(t *testing.T) {
	realHome := resolved(t, t.TempDir())
	if err := os.Mkdir(filepath.Join(realHome, "handbook"), 0o755); err != nil {
		t.Fatal(err)
	}
	linkedHome := filepath.Join(t.TempDir(), "brood")
	if err := os.Symlink(realHome, linkedHome); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(file, []byte(`{"recentProjects":["handbook"],"profiles":[],"linkedProjects":[],"openWorktrees":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := config.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	workspace := app.New(store)
	if err := workspace.MigrateLegacyProjects(linkedHome); err != nil {
		t.Fatal(err)
	}
	opened, err := workspace.LinkProject(filepath.Join(realHome, "handbook"))
	if err != nil || opened.Project == nil || *opened.Project != "handbook" || len(opened.Projects) != 1 {
		t.Errorf("the folder should open as the imported project: %v, %v", opened.Projects, err)
	}
}

func TestNamesMatchTheirSpellingOnDisk(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("Foo"))
	c.refused("POST", "/api/projects/open", `{"name":"FOO"}`, http.StatusNotFound)
	renamed := c.ok("PUT", "/api/projects", `{"from":"Foo","to":"foo"}`)
	if renamed["project"] != "foo" || len(renamed["recentProjects"].([]any)) != 1 {
		t.Errorf("got %v", renamed)
	}
}

func TestRenamingOntoAProjectWhoseFolderIsGoneIsRefused(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("a"))
	c.ok("POST", "/api/projects", c.newProject("b"))
	os.RemoveAll(filepath.Join(c.projectsDir, "a"))
	c.refused("PUT", "/api/projects", `{"from":"b","to":"a"}`, http.StatusConflict)
}

func linkBody(path string) string {
	body, _ := json.Marshal(map[string]string{"path": path})
	return string(body)
}

func resolved(t *testing.T, path string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

func TestAFolderOpensAsAProjectWhereItStands(t *testing.T) {
	c := newClient(t)
	folder := filepath.Join(resolved(t, t.TempDir()), "vault")
	os.MkdirAll(filepath.Join(folder, "notes"), 0o755)

	linked := c.ok("POST", "/api/projects/link", linkBody(folder+"/"))
	if linked["project"] != "vault" {
		t.Errorf("linking should open the folder under its own name: %v", linked)
	}
	roots := c.ok("GET", "/api/tree", "")["roots"].([]any)
	if len(roots) != 1 || roots[0].(map[string]any)["label"] != "notes" {
		t.Errorf("the tree should be the linked folder's: %v", roots)
	}
	projects := c.ok("GET", "/api/projects", "")["projects"].([]any)
	if len(projects) != 1 || projects[0].(map[string]any)["path"] != folder {
		t.Errorf("the linked project should be listed at its folder: %v", projects)
	}

	again := c.ok("POST", "/api/projects/link", linkBody(folder))
	if len(again["recentProjects"].([]any)) != 1 {
		t.Errorf("linking the same folder twice should open it, not add it: %v", again)
	}
	c.refused("POST", "/api/projects", c.newProject("vault"), http.StatusConflict)
}

func TestAProjectIsMadeInTheLocationGiven(t *testing.T) {
	c := newClient(t)
	parent := resolved(t, t.TempDir())
	body, _ := json.Marshal(map[string]string{"name": "vault", "parent": parent})
	made := c.ok("POST", "/api/projects", string(body))
	if made["project"] != "vault" || !exists(filepath.Join(parent, "vault", ".brood")) {
		t.Errorf("the project should be made in its location and opened: %v", made)
	}
	projects := c.ok("GET", "/api/projects", "")["projects"].([]any)
	if len(projects) != 1 || projects[0].(map[string]any)["path"] != filepath.Join(parent, "vault") {
		t.Errorf("got %v", projects)
	}
}

func TestAProjectLocationThatIsRelativeMissingOrTakenIsRefused(t *testing.T) {
	c := newClient(t)
	c.refused("POST", "/api/projects", `{"name":"vault"}`, http.StatusBadRequest)
	c.refused("POST", "/api/projects", `{"name":"vault","parent":"relative/place"}`, http.StatusBadRequest)
	missing, _ := json.Marshal(map[string]string{"name": "vault", "parent": filepath.Join(t.TempDir(), "missing")})
	c.refused("POST", "/api/projects", string(missing), http.StatusNotFound)

	parent := t.TempDir()
	os.MkdirAll(filepath.Join(parent, "vault"), 0o755)
	os.WriteFile(filepath.Join(parent, "vault", "mine.md"), []byte("mine"), 0o644)
	taken, _ := json.Marshal(map[string]string{"name": "vault", "parent": parent})
	c.refused("POST", "/api/projects", string(taken), http.StatusConflict)
	if !exists(filepath.Join(parent, "vault", "mine.md")) {
		t.Errorf("a folder already there should be left alone")
	}

	c.ok("POST", "/api/projects", c.newProject("handbook"))
	elsewhere, _ := json.Marshal(map[string]string{"name": "handbook", "parent": t.TempDir()})
	c.refused("POST", "/api/projects", string(elsewhere), http.StatusConflict)
}

func TestLinkingRefusesWhatIsNotAFolderOrNameIsTaken(t *testing.T) {
	c := newClient(t)
	c.refused("POST", "/api/projects/link", `{"path":"relative/vault"}`, http.StatusBadRequest)
	c.refused("POST", "/api/projects/link", linkBody(filepath.Join(t.TempDir(), "missing")), http.StatusNotFound)
	file := filepath.Join(t.TempDir(), "file.md")
	os.WriteFile(file, []byte("# file\n"), 0o644)
	c.refused("POST", "/api/projects/link", linkBody(file), http.StatusBadRequest)

	c.ok("POST", "/api/projects", c.newProject("vault"))
	other := filepath.Join(t.TempDir(), "vault")
	os.Mkdir(other, 0o755)
	c.refused("POST", "/api/projects/link", linkBody(other), http.StatusConflict)

	known := c.ok("POST", "/api/projects/link", linkBody(filepath.Join(c.projectsDir, "vault")))
	if known["project"] != "vault" {
		t.Errorf("a project's own folder should open as the project it is: %v", known)
	}
}

func TestRenamingAProjectLeavesItsFolderAndDeletingRemovesIt(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	folder := filepath.Join(t.TempDir(), "vault")
	os.Mkdir(folder, 0o755)
	c.ok("POST", "/api/projects/link", linkBody(folder))

	c.refused("PUT", "/api/projects", `{"from":"vault","to":"handbook"}`, http.StatusConflict)
	c.refused("PUT", "/api/projects", `{"from":"handbook","to":"vault"}`, http.StatusConflict)
	renamed := c.ok("PUT", "/api/projects", `{"from":"vault","to":"notes"}`)
	if renamed["project"] != "notes" {
		t.Errorf("rename should carry the open project: %v", renamed)
	}
	if _, err := os.Stat(folder); err != nil {
		t.Errorf("renaming should leave the folder as it was: %v", err)
	}

	after := c.ok("DELETE", "/api/projects?name=notes", "")
	if after["project"] != "handbook" {
		t.Errorf("deleting the open project should open the next recent one: %v", after)
	}
	if _, err := os.Stat(folder); !os.IsNotExist(err) {
		t.Errorf("deleting should remove the folder: %v", err)
	}
	c.refused("POST", "/api/projects/open", `{"name":"notes"}`, http.StatusNotFound)
}

func TestAProjectWhoseFolderIsGoneIsNotListed(t *testing.T) {
	c := newClient(t)
	folder := filepath.Join(t.TempDir(), "vault")
	os.Mkdir(folder, 0o755)
	c.ok("POST", "/api/projects/link", linkBody(folder))
	os.RemoveAll(folder)
	if projects := c.ok("GET", "/api/projects", "")["projects"].([]any); len(projects) != 0 {
		t.Errorf("a project whose folder is gone should not be listed: %v", projects)
	}
	c.ok("DELETE", "/api/projects?name=vault", "")
}

func TestSettingAProjectMakesItsContextFolder(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/projects", c.newProject("research"))
	folder := filepath.Join(t.TempDir(), "vault")
	os.Mkdir(folder, 0o755)
	c.ok("POST", "/api/projects/link", linkBody(folder))
	os.RemoveAll(filepath.Join(c.projectsDir, "handbook", ".brood"))
	c.ok("POST", "/api/projects/open", `{"name":"handbook"}`)
	for _, project := range []string{filepath.Join(c.projectsDir, "handbook"), filepath.Join(c.projectsDir, "research"), folder} {
		if info, err := os.Stat(filepath.Join(project, ".brood")); err != nil || !info.IsDir() {
			t.Errorf("%s should hold a .brood folder: %v", project, err)
		}
	}
	if projects := c.ok("GET", "/api/projects", "")["projects"].([]any); len(projects) != 3 {
		t.Errorf("a .brood folder should not be listed as a project: %v", projects)
	}
}

func TestLinkingRefusesAFolderHoldingOrInsideAProject(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	os.Mkdir(filepath.Join(c.projectsDir, "handbook", "repo"), 0o755)
	c.refused("POST", "/api/projects/link", linkBody(c.projectsDir), http.StatusBadRequest)
	c.refused("POST", "/api/projects/link", linkBody(filepath.Dir(c.projectsDir)), http.StatusBadRequest)
	c.refused("POST", "/api/projects/link", linkBody(filepath.Join(c.projectsDir, "handbook", "repo")), http.StatusBadRequest)
}

func TestAProjectReachedThroughASymlinkOpensAsItself(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/projects", c.newProject("research"))
	link := filepath.Join(t.TempDir(), "shortcut")
	if err := os.Symlink(filepath.Join(c.projectsDir, "handbook"), link); err != nil {
		t.Fatal(err)
	}
	opened := c.ok("POST", "/api/projects/link", linkBody(link))
	if opened["project"] != "handbook" || len(opened["recentProjects"].([]any)) != 2 {
		t.Errorf("the project should open, not be added again: %v", opened)
	}
}

func TestRecasingAProjectOntoAnotherProjectsNameIsRefused(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("notes"))
	folder := filepath.Join(t.TempDir(), "Notes")
	os.Mkdir(folder, 0o755)
	c.ok("POST", "/api/projects/link", linkBody(folder))
	c.refused("PUT", "/api/projects", `{"from":"Notes","to":"notes"}`, http.StatusConflict)
}

func TestReposAndDocsChangeTheTree(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	repo := c.ok("POST", "/api/repos", `{"name":"api"}`)
	if repo["root"] != "repo:api" || repo["entries"].([]any)[0].(map[string]any)["name"] != "README.md" {
		t.Errorf("got %v", repo)
	}
	c.refused("POST", "/api/repos", `{"name":"api"}`, http.StatusConflict)

	c.ok("POST", "/api/doc", `{"root":"repo:api","path":"notes","kind":"dir"}`)
	c.ok("POST", "/api/doc", `{"root":"repo:api","path":"notes/a.md","kind":"file"}`)
	c.refused("POST", "/api/doc", `{"root":"repo:api","path":"../out.md","kind":"file"}`, http.StatusBadRequest)
	c.ok("POST", "/api/doc/move", `{"root":"repo:api","from":"notes","to":"archive"}`)
	c.refused("POST", "/api/doc/move", `{"root":"repo:api","from":"README.md","to":"archive"}`, http.StatusConflict)

	roots := c.ok("GET", "/api/tree", "")["roots"].([]any)
	entries := roots[1].(map[string]any)["entries"].([]any)
	archive := entries[0].(map[string]any)
	if archive["path"] != "archive" || archive["children"].([]any)[0].(map[string]any)["path"] != "archive/a.md" {
		t.Errorf("got %v", entries)
	}

	c.ok("DELETE", "/api/doc?root=repo:api&path=archive", "")
	c.ok("DELETE", "/api/repos?name=api", "")
	c.refused("DELETE", "/api/repos?name=api", "", http.StatusNotFound)
}

func TestDocsReadAndWriteInTheProjectTheyName(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/repos", `{"name":"api"}`)

	c.ok("PUT", "/api/doc", `{"project":"handbook","root":"repo:api","path":"README.md","text":"# API\n"}`)
	if got := c.ok("GET", "/api/doc?project=handbook&root=repo:api&path=README.md", "")["text"]; got != "# API\n" {
		t.Errorf("got %q", got)
	}

	c.ok("POST", "/api/projects", c.newProject("other"))
	c.ok("POST", "/api/repos", `{"name":"api"}`)
	c.ok("PUT", "/api/doc", `{"project":"handbook","root":"repo:api","path":"README.md","text":"typed before the switch\n"}`)
	if body, _ := os.ReadFile(filepath.Join(c.projectsDir, "handbook", ".repos", "api", "local", "README.md")); string(body) != "typed before the switch\n" {
		t.Errorf("handbook holds %q", body)
	}
	if body, _ := os.ReadFile(filepath.Join(c.projectsDir, "other", ".repos", "api", "local", "README.md")); string(body) == "typed before the switch\n" {
		t.Error("the write landed in the project opened since")
	}

	c.refused("GET", "/api/doc?project=handbook&root=repo:api&path=gone.md", "", http.StatusNotFound)
	c.refused("GET", "/api/doc?project=handbook&root=repo:api&path=../out.md", "", http.StatusBadRequest)
	c.refused("GET", "/api/doc?project=nowhere&root=repo:api&path=README.md", "", http.StatusNotFound)
	c.refused("PUT", "/api/doc", `{"project":"handbook","root":"repo:api","path":"gone.md","text":"x"}`, http.StatusNotFound)
	c.refused("PUT", "/api/doc", `{"project":"handbook","root":"elsewhere","path":"README.md","text":"x"}`, http.StatusBadRequest)
}

func TestProfilesSwitchOnCreate(t *testing.T) {
	c := newClient(t)
	if got := c.ok("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`); got["profile"] != "you" {
		t.Errorf("got %v", got)
	}
	c.ok("POST", "/api/profiles", `{"name":"work","color":"#22d3ee"}`)
	if profiles := c.ok("GET", "/api/profiles", "")["profiles"].([]any); len(profiles) != 2 {
		t.Errorf("got %v", profiles)
	}
	c.refused("POST", "/api/profiles", `{"name":"work","color":"#000000"}`, http.StatusConflict)
	if got := c.ok("POST", "/api/profiles/open", `{"name":"you"}`); got["profile"] != "you" {
		t.Errorf("got %v", got)
	}
	c.refused("POST", "/api/profiles/open", `{"name":"nobody"}`, http.StatusNotFound)
}

func TestOnlyListedOriginsAreAllowed(t *testing.T) {
	c := newClient(t)
	for origin, want := range map[string]string{"http://site.test": "http://site.test", "http://evil.test": ""} {
		request := httptest.NewRequest(http.MethodOptions, "http://127.0.0.1:4242/api/config", nil)
		request.Header.Set("Origin", origin)
		recorder := httptest.NewRecorder()
		c.handler.ServeHTTP(recorder, request)
		if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != want {
			t.Errorf("%s: got %q", origin, got)
		}
	}
}

func TestAProfileStartsOnTheDefaultThemeAndSavesWhatItIsGiven(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	you := c.ok("GET", "/api/profiles", "")["profiles"].([]any)[0].(map[string]any)
	if you["theme"] != "sand" {
		t.Errorf("got %v", you)
	}

	c.ok("PUT", "/api/profiles", `{"from":"you","theme":"ink"}`)
	c.ok("PUT", "/api/profiles", `{"from":"you","color":"#22d3ee"}`)
	saved := c.ok("GET", "/api/profiles", "")["profiles"].([]any)[0].(map[string]any)
	if saved["name"] != "you" || saved["color"] != "#22d3ee" || saved["theme"] != "ink" {
		t.Errorf("one change should leave the others as they were: %v", saved)
	}
	c.refused("PUT", "/api/profiles", `{"from":"nobody","theme":"ink"}`, http.StatusNotFound)
	c.refused("PUT", "/api/profiles", `{"from":"you","color":"teal"}`, http.StatusBadRequest)
	c.refused("PUT", "/api/profiles", `{"from":"you","theme":"../ink"}`, http.StatusBadRequest)
}

func TestAProfileKeepsOnlyTheAgentLinesItWrote(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	commandsOf := func() map[string]any {
		return c.ok("GET", "/api/profiles", "")["profiles"].([]any)[0].(map[string]any)["agentCommands"].(map[string]any)
	}
	if written := commandsOf(); len(written) != 0 {
		t.Errorf("a new profile wrote %v", written)
	}

	c.ok("PUT", "/api/profiles", `{"from":"you","agentCommands":{"claude":"  claude --model opus  ","muse":"muse"}}`)
	if written := commandsOf(); written["claude"] != "claude --model opus" || written["muse"] != "muse" {
		t.Errorf("got %v", written)
	}
	c.ok("PUT", "/api/profiles", `{"from":"you","agentCommands":{"muse":""}}`)
	if written := commandsOf(); len(written) != 1 || written["claude"] != "claude --model opus" {
		t.Errorf("an empty line should put muse back on its default and leave claude: %v", written)
	}
	c.refused("PUT", "/api/profiles", `{"from":"you","agentCommands":{"nobody":"x"}}`, http.StatusBadRequest)
}

func TestTheAgentsAreListedWithTheirDefaults(t *testing.T) {
	c := newClient(t)
	agents := c.ok("GET", "/api/agents", "")["agents"].([]any)
	ids := []any{}
	for _, agent := range agents {
		ids = append(ids, agent.(map[string]any)["id"])
	}
	if len(ids) != 3 || ids[0] != "claude" || ids[1] != "muse" || ids[2] != "codex" {
		t.Errorf("got %v", ids)
	}
	if line := agents[0].(map[string]any)["defaultCommand"]; line != `claude --dangerously-skip-permissions --mcp-config "$BROOD_MCP_CONFIG" --append-system-prompt "$BROOD_BRIEF"` {
		t.Errorf("got %v", line)
	}
}

func TestRenamingAProfileCarriesWhichOneIsOpen(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"work","color":"#22d3ee"}`)
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)

	renamed := c.ok("PUT", "/api/profiles", `{"from":"you","name":"ada"}`)
	if renamed["profile"] != "ada" {
		t.Errorf("got %v", renamed)
	}
	names := []any{}
	for _, profile := range c.ok("GET", "/api/profiles", "")["profiles"].([]any) {
		names = append(names, profile.(map[string]any)["name"])
	}
	if len(names) != 2 || names[0] != "work" || names[1] != "ada" {
		t.Errorf("got %v", names)
	}
	c.refused("PUT", "/api/profiles", `{"from":"ada","name":"work"}`, http.StatusConflict)
	c.refused("PUT", "/api/profiles", `{"from":"ada","name":".ada"}`, http.StatusBadRequest)
	c.refused("PUT", "/api/profiles", `{"from":"ada","name":""}`, http.StatusBadRequest)
}

func TestProjectsAreListedWithTheirFolders(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	project := c.ok("GET", "/api/projects", "")["projects"].([]any)[0].(map[string]any)
	if project["name"] != "handbook" || project["path"] != filepath.Join(c.projectsDir, "handbook") {
		t.Errorf("got %v", project)
	}
}

func TestDeletingAProfileOpensTheNextAndKeepsEveryProject(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"work","color":"#c084fc"}`)
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#22d3ee"}`)
	c.ok("POST", "/api/projects", c.newProject("handbook"))

	after := c.ok("DELETE", "/api/profiles?name=you", "")
	if after["profile"] != "work" || after["project"] != "handbook" {
		t.Errorf("got %v", after)
	}
	if profiles := c.ok("GET", "/api/profiles", "")["profiles"].([]any); len(profiles) != 1 || profiles[0].(map[string]any)["name"] != "work" {
		t.Errorf("got %v", profiles)
	}
	if _, err := os.Stat(filepath.Join(c.projectsDir, "handbook")); err != nil {
		t.Errorf("the project should stay: %v", err)
	}

	if last := c.ok("DELETE", "/api/profiles?name=work", ""); last["profile"] != nil || last["project"] != "handbook" {
		t.Errorf("got %v", last)
	}
	c.refused("DELETE", "/api/profiles?name=nobody", "", http.StatusNotFound)
}

func TestOnlyListedOriginsCanFollowChanges(t *testing.T) {
	c := newClient(t)
	request := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4242/api/events", nil)
	request.Header.Set("Origin", "http://evil.test")
	recorder := httptest.NewRecorder()
	c.handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Errorf("got %d", recorder.Code)
	}
}
