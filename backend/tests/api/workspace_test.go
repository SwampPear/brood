package api_test

import (
	. "github.com/SwampPear/brood/backend/internal/api"

	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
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
	workspace   *app.Workspace
}

func newClient(t *testing.T) client {
	t.Helper()
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	workspace, shells := app.New(store), terminal.NewShells()
	return client{t: t, handler: Routes(workspace, shells, watch.NewHub(), brokerOf(workspace, shells), automationsOf(workspace, shells), []string{"http://site.test"}), projectsDir: resolved(t, t.TempDir()), workspace: workspace}
}

// newClientWithProfile is a client with the profile you open.
func newClientWithProfile(t *testing.T) client {
	t.Helper()
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	return c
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

func resolved(t *testing.T, path string) string {
	t.Helper()
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

func namesOf(listed []any) []any {
	names := []any{}
	for _, item := range listed {
		names = append(names, item.(map[string]any)["name"])
	}
	return names
}

func linkBody(path string) string {
	body, _ := json.Marshal(map[string]string{"path": path})
	return string(body)
}

// folderHoldingRepos is a folder made outside the app that is a brood project, as Open Project wants.
func folderHoldingRepos(t *testing.T, name string) string {
	t.Helper()
	folder := filepath.Join(resolved(t, t.TempDir()), name)
	if err := os.MkdirAll(filepath.Join(folder, ".repos"), 0o755); err != nil {
		t.Fatal(err)
	}
	return folder
}

func TestFirstRunHasNothingOpen(t *testing.T) {
	c := newClient(t)
	config := c.ok("GET", "/api/config", "")
	if config["project"] != nil || config["profile"] != nil {
		t.Errorf("got %v", config)
	}
	if roots := c.ok("GET", "/api/tree", "")["roots"].([]any); len(roots) != 0 {
		t.Errorf("got %v", roots)
	}
	if projects := c.ok("GET", "/api/projects", "")["projects"].([]any); len(projects) != 0 {
		t.Errorf("got %v", projects)
	}
}

func TestProjectsAreMadeOpenedRenamedAndDeletedWhereTheyStand(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	opened := c.ok("POST", "/api/projects", c.newProject("research"))
	if opened["project"] != "research" || !exists(filepath.Join(c.projectsDir, "research", ".repos")) || !exists(filepath.Join(c.projectsDir, "research", ".brood")) {
		t.Errorf("creating should make the folder in its location and open it: %v", opened)
	}
	c.refused("POST", "/api/projects", c.newProject("research"), http.StatusConflict)
	c.refused("POST", "/api/projects/open", `{"name":"missing"}`, http.StatusNotFound)
	c.refused("POST", "/api/projects", c.newProject("../escape"), http.StatusBadRequest)

	renamed := c.ok("PUT", "/api/projects", `{"from":"research","to":"papers"}`)
	if renamed["project"] != "papers" || !exists(filepath.Join(c.projectsDir, "papers", ".repos")) || exists(filepath.Join(c.projectsDir, "research")) {
		t.Errorf("renaming should move the folder and carry the open project: %v", renamed)
	}
	after := c.ok("DELETE", "/api/projects?name=papers", "")
	if after["project"] != "handbook" {
		t.Errorf("deleting the open project should open the next one: %v", after)
	}
	if exists(filepath.Join(c.projectsDir, "papers")) {
		t.Error("the folder should be gone")
	}
	if last := c.ok("DELETE", "/api/projects?name=handbook", ""); last["project"] != nil {
		t.Errorf("deleting the last project should leave none open: %v", last)
	}
}

func TestOnlyFoldersHoldingReposOpenAsProjects(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	loose := filepath.Join(c.projectsDir, "loose")
	os.MkdirAll(loose, 0o755)
	os.WriteFile(filepath.Join(loose, "mine.md"), []byte("mine"), 0o644)

	c.refused("POST", "/api/projects/link", linkBody(loose), http.StatusBadRequest)
	c.refused("POST", "/api/projects", c.newProject("loose"), http.StatusConflict)
	c.refused("PUT", "/api/projects", `{"from":"handbook","to":"loose"}`, http.StatusConflict)
	if !exists(filepath.Join(loose, "mine.md")) {
		t.Error("a folder already there should be left alone")
	}
	if names := namesOf(c.ok("GET", "/api/projects", "")["projects"].([]any)); len(names) != 1 || names[0] != "handbook" {
		t.Errorf("a folder without .repos should not become a project: %v", names)
	}

	found := folderHoldingRepos(t, "found")
	if opened := c.ok("POST", "/api/projects/link", linkBody(found)); opened["project"] != "found" {
		t.Errorf("a folder holding .repos should open where it stands: %v", opened)
	}
}

func TestAProjectRemovedOutsideTheAppCanStillBeForgotten(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("kept"))
	c.ok("POST", "/api/projects", c.newProject("open"))
	os.RemoveAll(filepath.Join(c.projectsDir, "open"))
	c.refused("GET", "/api/tree", "", http.StatusNotFound)
	if projects := c.ok("GET", "/api/projects", "")["projects"].([]any); len(projects) != 1 {
		t.Errorf("a project whose folder is gone should not be listed: %v", projects)
	}

	after := c.ok("DELETE", "/api/projects?name=open", "")
	if after["project"] != "kept" {
		t.Errorf("should open the project that is left: %v", after)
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

func TestNamesMatchTheirSpellingOnDisk(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("Foo"))
	c.refused("POST", "/api/projects/open", `{"name":"FOO"}`, http.StatusNotFound)
	renamed := c.ok("PUT", "/api/projects", `{"from":"Foo","to":"foo"}`)
	if renamed["project"] != "foo" {
		t.Errorf("got %v", renamed)
	}
	if names := namesOf(c.ok("GET", "/api/projects", "")["projects"].([]any)); len(names) != 1 || names[0] != "foo" {
		t.Errorf("got %v", names)
	}
}

func TestRenamingOntoAProjectWhoseFolderIsGoneTakesItsName(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("a"))
	c.ok("POST", "/api/projects", c.newProject("b"))
	os.RemoveAll(filepath.Join(c.projectsDir, "a"))
	c.ok("PUT", "/api/projects", `{"from":"b","to":"a"}`)
	projects := c.ok("GET", "/api/projects", "")["projects"].([]any)
	if len(projects) != 1 || projects[0].(map[string]any)["path"] != filepath.Join(c.projectsDir, "a") {
		t.Errorf("the gone project should be forgotten and its name go to the renamed folder: %v", projects)
	}
	if opened := c.ok("POST", "/api/projects/open", `{"name":"a"}`); opened["project"] != "a" {
		t.Errorf("got %v", opened)
	}
}

func TestAFolderOpensAsAProjectWhereItStands(t *testing.T) {
	c := newClient(t)
	folder := folderHoldingRepos(t, "vault")
	os.MkdirAll(filepath.Join(folder, "notes"), 0o755)

	linked := c.ok("POST", "/api/projects/link", linkBody(folder+"/"))
	if linked["project"] != "vault" {
		t.Errorf("linking should open the folder under its own name: %v", linked)
	}
	roots := c.ok("GET", "/api/tree", "")["roots"].([]any)
	if len(roots) != 1 || roots[0].(map[string]any)["entries"].([]any)[0].(map[string]any)["name"] != "notes" {
		t.Errorf("the tree should be the linked folder's: %v", roots)
	}
	projects := c.ok("GET", "/api/projects", "")["projects"].([]any)
	if len(projects) != 1 || projects[0].(map[string]any)["path"] != folder {
		t.Errorf("the linked project should be listed at its folder: %v", projects)
	}

	c.ok("POST", "/api/projects/link", linkBody(folder))
	if again := c.ok("GET", "/api/projects", "")["projects"].([]any); len(again) != 1 {
		t.Errorf("linking the same folder twice should open it, not add it: %v", again)
	}
	c.refused("POST", "/api/projects", c.newProject("vault"), http.StatusConflict)
}

func TestAProjectIsMadeInTheLocationGiven(t *testing.T) {
	c := newClient(t)
	parent := resolved(t, t.TempDir())
	body, _ := json.Marshal(map[string]string{"name": "vault", "parent": parent})
	made := c.ok("POST", "/api/projects", string(body))
	if made["project"] != "vault" || !exists(filepath.Join(parent, "vault", ".brood")) || !exists(filepath.Join(parent, "vault", ".repos")) {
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
	c.refused("POST", "/api/projects/link", linkBody(folderHoldingRepos(t, "vault")), http.StatusConflict)

	known := c.ok("POST", "/api/projects/link", linkBody(filepath.Join(c.projectsDir, "vault")))
	if known["project"] != "vault" {
		t.Errorf("a project's own folder should open as the project it is: %v", known)
	}
}

func TestRenamingAProjectRenamesItsFolderWhereItStandsAndDeletingRemovesIt(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	folder := folderHoldingRepos(t, "vault")
	c.ok("POST", "/api/projects/link", linkBody(folder))

	c.refused("PUT", "/api/projects", `{"from":"vault","to":"handbook"}`, http.StatusConflict)
	c.refused("PUT", "/api/projects", `{"from":"handbook","to":"vault"}`, http.StatusConflict)
	renamed := c.ok("PUT", "/api/projects", `{"from":"vault","to":"notes"}`)
	if renamed["project"] != "notes" {
		t.Errorf("rename should carry the open project: %v", renamed)
	}
	moved := filepath.Join(filepath.Dir(folder), "notes")
	if exists(folder) || !exists(filepath.Join(moved, ".repos")) {
		t.Errorf("renaming should rename the folder where it stands")
	}
	if projects := c.ok("GET", "/api/projects", "")["projects"].([]any); projects[1].(map[string]any)["path"] != moved {
		t.Errorf("the project should be listed at its new folder: %v", projects)
	}

	after := c.ok("DELETE", "/api/projects?name=notes", "")
	if after["project"] != "handbook" {
		t.Errorf("deleting the open project should open the most recent other: %v", after)
	}
	if exists(moved) {
		t.Errorf("deleting should remove the folder")
	}
	c.refused("POST", "/api/projects/open", `{"name":"notes"}`, http.StatusNotFound)
}

func TestAProjectWhoseFolderIsGoneIsNotListed(t *testing.T) {
	c := newClient(t)
	folder := folderHoldingRepos(t, "vault")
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
	folder := folderHoldingRepos(t, "vault")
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
	if projects := c.ok("GET", "/api/projects", "")["projects"].([]any); opened["project"] != "handbook" || len(projects) != 2 {
		t.Errorf("the project should open, not be added again: %v", opened)
	}
}

func TestRecasingAProjectOntoAnotherProjectsNameIsRefused(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("notes"))
	folder := folderHoldingRepos(t, "Notes")
	c.ok("POST", "/api/projects/link", linkBody(folder))
	c.refused("PUT", "/api/projects", `{"from":"Notes","to":"notes"}`, http.StatusConflict)
}

func TestReposAndDocsChangeTheTree(t *testing.T) {
	c := newClientWithProfile(t)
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
	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/repos", `{"name":"api"}`)

	c.ok("PUT", "/api/doc", `{"project":"handbook","root":"repo:api","path":"README.md","text":"# API\n"}`)
	if got := c.ok("GET", "/api/doc?project=handbook&root=repo:api&path=README.md", "")["text"]; got != "# API\n" {
		t.Errorf("got %q", got)
	}

	c.ok("POST", "/api/projects", c.newProject("other"))
	c.ok("POST", "/api/repos", `{"name":"api"}`)
	c.ok("PUT", "/api/doc", `{"project":"handbook","root":"repo:api","path":"README.md","text":"typed before the switch\n"}`)
	if body, _ := os.ReadFile(filepath.Join(c.projectsDir, "handbook", ".repos", "api", "README.md")); string(body) != "typed before the switch\n" {
		t.Errorf("handbook holds %q", body)
	}
	if body, _ := os.ReadFile(filepath.Join(c.projectsDir, "other", ".repos", "api", "README.md")); string(body) == "typed before the switch\n" {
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

func TestAProfileKeepsOnlyTheTerminalAgentLinesItWrote(t *testing.T) {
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

func TestAProfileKeepsOnlyTheTerminalAgentsItSwitchedNudgesOffFor(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	nudgesOf := func() map[string]any {
		return c.ok("GET", "/api/profiles", "")["profiles"].([]any)[0].(map[string]any)["nudges"].(map[string]any)
	}
	if kept := nudgesOf(); len(kept) != 0 {
		t.Errorf("a new profile should nudge every agent: %v", kept)
	}
	c.ok("PUT", "/api/profiles", `{"from":"you","nudges":{"codex":false}}`)
	if kept := nudgesOf(); len(kept) != 1 || kept["codex"] != false {
		t.Errorf("got %v", kept)
	}
	c.ok("PUT", "/api/profiles", `{"from":"you","nudges":{"codex":true}}`)
	if kept := nudgesOf(); len(kept) != 0 {
		t.Errorf("switching codex back on should forget it: %v", kept)
	}
	c.refused("PUT", "/api/profiles", `{"from":"you","nudges":{"nobody":false}}`, http.StatusBadRequest)
}

func TestAProjectsTreeShowsItsDotNamesButNotItsReposOrBroodsFolder(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	project := filepath.Join(c.projectsDir, "p")
	c.ok("POST", "/api/projects", c.newProject("p"))
	os.MkdirAll(filepath.Join(project, ".agents"), 0o755)
	os.WriteFile(filepath.Join(project, ".agents", "review.md"), []byte("review\n"), 0o644)
	os.WriteFile(filepath.Join(project, ".brood", "kept.md"), []byte("kept\n"), 0o644)

	listed, _ := json.Marshal(c.ok("GET", "/api/tree", "")["roots"].([]any)[0])
	if said := string(listed); !strings.Contains(said, `".agents/review.md"`) || strings.Contains(said, ".repos") || strings.Contains(said, ".brood") {
		t.Errorf("the project's tree is %s", said)
	}
}

func TestTheTerminalAgentsAreListedWithTheirDefaults(t *testing.T) {
	c := newClient(t)
	terminalAgents := c.ok("GET", "/api/agents", "")["agents"].([]any)
	ids := []any{}
	for _, terminalAgent := range terminalAgents {
		ids = append(ids, terminalAgent.(map[string]any)["id"])
	}
	if len(ids) != 3 || ids[0] != "claude" || ids[1] != "muse" || ids[2] != "codex" {
		t.Errorf("got %v", ids)
	}
	if line := terminalAgents[0].(map[string]any)["defaultCommand"]; line != `claude --dangerously-skip-permissions --mcp-config "$BROOD_MCP_CONFIG" --append-system-prompt "$BROOD_BRIEF"` {
		t.Errorf("got %v", line)
	}
	if models := terminalAgents[0].(map[string]any)["models"].([]any); !slices.Contains(models, any("opus")) {
		t.Errorf("claude is offered the models %v", models)
	}
	if models, listed := terminalAgents[2].(map[string]any)["models"].([]any); !listed || len(models) != 0 {
		t.Errorf("codex is offered the models %v", terminalAgents[2].(map[string]any)["models"])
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

func TestOpeningAnotherProfileKeepsTheProjectOpenAndEveryProjectListed(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"work","color":"#c084fc"}`)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#22d3ee"}`)

	if opened := c.ok("POST", "/api/profiles/open", `{"name":"you"}`); opened["project"] != "handbook" {
		t.Errorf("projects belong to no profile, so the open one should stay open: %v", opened)
	}
	c.ok("POST", "/api/projects", c.newProject("research"))
	c.ok("POST", "/api/profiles/open", `{"name":"work"}`)
	if names := namesOf(c.ok("GET", "/api/projects", "")["projects"].([]any)); len(names) != 2 || names[0] != "handbook" || names[1] != "research" {
		t.Errorf("every profile should list every project: %v", names)
	}
}

func TestAProjectMovedOutsideTheAppOpensAgainFromItsNewFolder(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/projects", c.newProject("research"))
	moved := filepath.Join(resolved(t, t.TempDir()), "handbook")
	if err := os.Rename(filepath.Join(c.projectsDir, "handbook"), moved); err != nil {
		t.Fatal(err)
	}

	if opened := c.ok("POST", "/api/projects/link", linkBody(moved)); opened["project"] != "handbook" {
		t.Errorf("the moved folder should open under its name: %v", opened)
	}
	projects := c.ok("GET", "/api/projects", "")["projects"].([]any)
	if len(projects) != 2 || projects[0].(map[string]any)["path"] != moved {
		t.Errorf("the project should be listed once, at its new folder: %v", projects)
	}
}

func TestDeletingAProjectWhoseFolderIsNoLongerAProjectLeavesTheFolder(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/projects", c.newProject("research"))
	folder := filepath.Join(c.projectsDir, "handbook")
	os.RemoveAll(filepath.Join(folder, ".repos"))
	os.WriteFile(filepath.Join(folder, "important.txt"), []byte("keep"), 0o644)

	c.ok("DELETE", "/api/projects?name=handbook", "")
	if !exists(filepath.Join(folder, "important.txt")) {
		t.Error("a folder that is no longer a project should be forgotten, not removed")
	}
	if names := namesOf(c.ok("GET", "/api/projects", "")["projects"].([]any)); len(names) != 1 || names[0] != "research" {
		t.Errorf("got %v", names)
	}
}

func TestRenamingOntoTheOpenProjectWhoseFolderIsGoneOpensTheRenamedOneAndDeletingItSparesNoOther(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", c.newProject("b"))
	c.ok("POST", "/api/projects", c.newProject("c"))
	gone := filepath.Join(resolved(t, t.TempDir()), "a")
	os.MkdirAll(filepath.Join(gone, ".repos"), 0o755)
	c.ok("POST", "/api/projects/link", linkBody(gone))
	os.RemoveAll(gone)

	renamed := filepath.Join(c.projectsDir, "a")
	c.ok("PUT", "/api/projects", `{"from":"b","to":"a"}`)
	if listed := c.ok("GET", "/api/projects", ""); len(listed["projects"].([]any)) != 2 {
		t.Errorf("got %v", listed)
	}
	c.ok("POST", "/api/doc", `{"root":"project","path":"notes.md","kind":"file"}`)
	if !exists(filepath.Join(renamed, "notes.md")) {
		t.Fatal("the renamed folder should be the open project, not the gone one")
	}
	c.ok("DELETE", "/api/projects?name=a", "")
	if exists(renamed) || !exists(filepath.Join(c.projectsDir, "c")) {
		t.Error("deleting a should remove only the folder that holds the name a")
	}
}
