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
	// home is the brood home the client's profiles are folders of.
	home string
	// projectsDir is the folder of the profile newClientWithProfile opens, which its projects are made in.
	projectsDir string
	workspace   *app.Workspace
}

func newClient(t *testing.T) client {
	t.Helper()
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	broodHome := resolved(t, t.TempDir())
	workspace := app.New(store, broodHome)
	return client{t: t, handler: Routes(workspace, terminal.NewShells(), watch.NewHub(), []string{"http://site.test"}, "test-token"), home: broodHome, projectsDir: filepath.Join(broodHome, "you"), workspace: workspace}
}

// newClientWithProfile is a client with the profile you open, which every project is made in.
func newClientWithProfile(t *testing.T) client {
	t.Helper()
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	return c
}

func newProjectNamed(name string) string {
	body, _ := json.Marshal(map[string]string{"name": name})
	return string(body)
}

func (c client) newProject(name string) string { return newProjectNamed(name) }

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

func TestFirstRunHasNothingOpen(t *testing.T) {
	c := newClient(t)
	config := c.ok("GET", "/api/config", "")
	if config["project"] != nil || config["profile"] != nil {
		t.Errorf("got %v", config)
	}
	if roots := c.ok("GET", "/api/tree", "")["roots"].([]any); len(roots) != 0 {
		t.Errorf("got %v", roots)
	}
	c.refused("POST", "/api/projects", c.newProject("handbook"), http.StatusNotFound)
}

func TestProjectsAreMadeOpenedRenamedAndDeletedInTheProfilesFolder(t *testing.T) {
	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	opened := c.ok("POST", "/api/projects", c.newProject("research"))
	if opened["project"] != "research" || !exists(filepath.Join(c.projectsDir, "research", ".repos")) || !exists(filepath.Join(c.projectsDir, "research", ".brood")) {
		t.Errorf("creating should make the folder in the profile's and open it: %v", opened)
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

func TestOnlyFoldersHoldingReposAreProjects(t *testing.T) {
	c := newClientWithProfile(t)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	os.MkdirAll(filepath.Join(c.projectsDir, "loose"), 0o755)
	os.WriteFile(filepath.Join(c.projectsDir, "loose", "mine.md"), []byte("mine"), 0o644)
	os.MkdirAll(filepath.Join(c.projectsDir, "found", ".repos"), 0o755)

	projects := c.ok("GET", "/api/projects", "")["projects"].([]any)
	if names := namesOf(projects); len(names) != 2 || names[0] != "found" || names[1] != "handbook" {
		t.Errorf("a folder holding .repos should be listed, and one without not: %v", projects)
	}
	if projects[1].(map[string]any)["path"] != filepath.Join(c.projectsDir, "handbook") {
		t.Errorf("got %v", projects)
	}
	c.refused("POST", "/api/projects/open", `{"name":"loose"}`, http.StatusBadRequest)
	c.refused("POST", "/api/projects", c.newProject("loose"), http.StatusConflict)
	c.refused("PUT", "/api/projects", `{"from":"handbook","to":"loose"}`, http.StatusConflict)
	if !exists(filepath.Join(c.projectsDir, "loose", "mine.md")) {
		t.Error("a folder already there should be left alone")
	}
	if opened := c.ok("POST", "/api/projects/open", `{"name":"found"}`); opened["project"] != "found" {
		t.Errorf("a project put in the folder by hand should open: %v", opened)
	}
}

func TestAProjectRemovedOutsideTheAppCanStillBeForgotten(t *testing.T) {
	c := newClientWithProfile(t)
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
	c := newClientWithProfile(t)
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
	c := newClientWithProfile(t)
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

func TestProfilesAreFoldersOfTheHomeHoldingAProfileFile(t *testing.T) {
	c := newClientWithProfile(t)
	saved, err := os.ReadFile(filepath.Join(c.home, "you", "profile.json"))
	if err != nil || !strings.Contains(string(saved), `"color": "#c084fc"`) || strings.Contains(string(saved), `"name"`) {
		t.Errorf("the profile's settings should be saved in its folder, without its name: %s %v", saved, err)
	}
	os.MkdirAll(filepath.Join(c.home, "loose"), 0o755)
	os.MkdirAll(filepath.Join(c.home, "found"), 0o755)
	os.WriteFile(filepath.Join(c.home, "found", "profile.json"), []byte(`{"color":"#22d3ee","theme":"ink"}`), 0o644)

	profiles := c.ok("GET", "/api/profiles", "")["profiles"].([]any)
	if names := namesOf(profiles); len(names) != 2 || names[0] != "found" || names[1] != "you" {
		t.Errorf("a folder holding profile.json should be a profile, and one without not: %v", profiles)
	}
	if found := profiles[0].(map[string]any); found["theme"] != "ink" || found["color"] != "#22d3ee" {
		t.Errorf("got %v", found)
	}
	c.refused("POST", "/api/profiles/open", `{"name":"loose"}`, http.StatusNotFound)
	c.refused("POST", "/api/profiles", `{"name":"loose","color":"#000000"}`, http.StatusConflict)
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

func TestRenamingAProfileRenamesItsFolderAndCarriesItsProjects(t *testing.T) {
	c, _, _ := handbookWithRepo(t)
	c.ok("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	c.ok("POST", "/api/profiles", `{"name":"work","color":"#22d3ee"}`)
	c.ok("POST", "/api/profiles/open", `{"name":"you"}`)

	renamed := c.ok("PUT", "/api/profiles", `{"from":"you","name":"ada"}`)
	if renamed["profile"] != "ada" || renamed["project"] != "handbook" {
		t.Errorf("the profile and its open project should stay open: %v", renamed)
	}
	if exists(filepath.Join(c.home, "you")) || !exists(filepath.Join(c.home, "ada", "handbook", ".repos", "api")) {
		t.Error("the profile's folder should move with its projects")
	}
	if names := namesOf(c.ok("GET", "/api/profiles", "")["profiles"].([]any)); len(names) != 2 || names[0] != "ada" || names[1] != "work" {
		t.Errorf("got %v", names)
	}
	worktree := filepath.Join(c.home, "ada", "handbook", ".brood", "worktrees", "api", "feature")
	if branch := gitIn(t, worktree, "branch", "--show-current"); branch != "feature" {
		t.Errorf("the worktree should still be a checkout of its repo: %q", branch)
	}
	if _, open := branchesOf(c, "repo:api"); len(open) != 1 {
		t.Errorf("the open worktree should stay open: %v", open)
	}
	c.refused("PUT", "/api/profiles", `{"from":"ada","name":"work"}`, http.StatusConflict)
	c.refused("PUT", "/api/profiles", `{"from":"ada","name":".ada"}`, http.StatusBadRequest)
	c.refused("PUT", "/api/profiles", `{"from":"ada","name":""}`, http.StatusBadRequest)
}

func TestDeletingAProfileRemovesItsFolderWithItsProjectsAndOpensTheNext(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"work","color":"#c084fc"}`)
	c.ok("POST", "/api/projects", c.newProject("diary"))
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#22d3ee"}`)
	c.ok("POST", "/api/projects", c.newProject("handbook"))

	after := c.ok("DELETE", "/api/profiles?name=you", "")
	if after["profile"] != "work" || after["project"] != "diary" {
		t.Errorf("the next profile should open on its own project: %v", after)
	}
	if exists(filepath.Join(c.home, "you")) {
		t.Error("the profile's folder and its projects should be gone")
	}
	if names := namesOf(c.ok("GET", "/api/profiles", "")["profiles"].([]any)); len(names) != 1 || names[0] != "work" {
		t.Errorf("got %v", names)
	}
	if last := c.ok("DELETE", "/api/profiles?name=work", ""); last["profile"] != nil || last["project"] != nil {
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

func TestEachProfileListsAndOpensOnlyItsOwnProjects(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"work","color":"#c084fc"}`)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#22d3ee"}`)
	if projects := c.ok("GET", "/api/projects", "")["projects"].([]any); len(projects) != 0 {
		t.Errorf("a new profile should have no projects: %v", projects)
	}
	c.refused("POST", "/api/projects/open", `{"name":"handbook"}`, http.StatusNotFound)
	c.ok("POST", "/api/projects", c.newProject("handbook"))
	if !exists(filepath.Join(c.home, "work", "handbook")) || !exists(filepath.Join(c.home, "you", "handbook")) {
		t.Error("each profile's handbook should be a folder of its own")
	}

	back := c.ok("POST", "/api/profiles/open", `{"name":"work"}`)
	if back["project"] != "handbook" {
		t.Errorf("switching back should open the profile's own project: %v", back)
	}
	c.ok("DELETE", "/api/projects?name=handbook", "")
	c.ok("POST", "/api/profiles/open", `{"name":"you"}`)
	if names := namesOf(c.ok("GET", "/api/projects", "")["projects"].([]any)); len(names) != 1 {
		t.Errorf("deleting work's handbook should leave yours: %v", names)
	}
}
