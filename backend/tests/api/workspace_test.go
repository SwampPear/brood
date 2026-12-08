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
	home    string
}

func newClient(t *testing.T) client {
	t.Helper()
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	ctx, err := app.New(home, store)
	if err != nil {
		t.Fatal(err)
	}
	return client{t: t, handler: Routes(ctx, terminal.NewShells(), watch.NewHub(), []string{"http://site.test"}, "test-token"), home: home}
}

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
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	opened := c.ok("POST", "/api/projects", `{"name":"research"}`)
	if opened["project"] != "research" {
		t.Errorf("creating should open: %v", opened)
	}
	c.refused("POST", "/api/projects", `{"name":"research"}`, http.StatusConflict)
	c.refused("POST", "/api/projects/open", `{"name":"missing"}`, http.StatusNotFound)
	c.refused("POST", "/api/projects", `{"name":"../escape"}`, http.StatusBadRequest)

	renamed := c.ok("PUT", "/api/projects", `{"from":"research","to":"papers"}`)
	if renamed["project"] != "papers" || renamed["recentProjects"].([]any)[0] != "papers" {
		t.Errorf("rename should carry the open project and recents: %v", renamed)
	}
	after := c.ok("DELETE", "/api/projects?name=papers", "")
	if after["project"] != "handbook" {
		t.Errorf("deleting the open project should open the next recent one: %v", after)
	}
	if _, err := os.Stat(filepath.Join(c.home, "papers")); !os.IsNotExist(err) {
		t.Errorf("the folder should be gone: %v", err)
	}
}

func TestAProjectRemovedOutsideTheAppCanStillBeForgotten(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"gone"}`)
	c.ok("POST", "/api/projects", `{"name":"kept"}`)
	c.ok("POST", "/api/projects", `{"name":"open"}`)
	os.RemoveAll(filepath.Join(c.home, "gone"))
	os.RemoveAll(filepath.Join(c.home, "open"))
	c.refused("GET", "/api/tree", "", http.StatusNotFound)

	after := c.ok("DELETE", "/api/projects?name=open", "")
	if after["project"] != "kept" {
		t.Errorf("should skip the recent project that is gone too: %v", after)
	}
	c.refused("DELETE", "/api/projects?name=never", "", http.StatusNotFound)
}

func TestNamesMatchTheirSpellingOnDisk(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"Foo"}`)
	c.refused("POST", "/api/projects/open", `{"name":"FOO"}`, http.StatusNotFound)
	renamed := c.ok("PUT", "/api/projects", `{"from":"Foo","to":"foo"}`)
	if renamed["project"] != "foo" || len(renamed["recentProjects"].([]any)) != 1 {
		t.Errorf("got %v", renamed)
	}
}

func TestRenamingOntoARecentNameListsItOnce(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"a"}`)
	c.ok("POST", "/api/projects", `{"name":"b"}`)
	c.ok("DELETE", "/api/projects?name=a", "")
	c.ok("POST", "/api/projects", `{"name":"a"}`)
	os.RemoveAll(filepath.Join(c.home, "a"))
	renamed := c.ok("PUT", "/api/projects", `{"from":"b","to":"a"}`)
	if recents := renamed["recentProjects"].([]any); len(recents) != 1 || recents[0] != "a" {
		t.Errorf("got %v", recents)
	}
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

func TestALinkedProjectOpensWhereItStands(t *testing.T) {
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
	if _, err := os.Stat(filepath.Join(c.home, "vault")); !os.IsNotExist(err) {
		t.Errorf("linking should put nothing in the home: %v", err)
	}
	projects := c.ok("GET", "/api/projects", "")["projects"].([]any)
	if len(projects) != 1 || projects[0].(map[string]any)["path"] != folder || projects[0].(map[string]any)["linked"] != true {
		t.Errorf("the linked project should be listed at its folder: %v", projects)
	}

	again := c.ok("POST", "/api/projects/link", linkBody(folder))
	if len(again["recentProjects"].([]any)) != 1 {
		t.Errorf("linking the same folder twice should open it, not add it: %v", again)
	}
	c.refused("POST", "/api/projects", `{"name":"vault"}`, http.StatusConflict)
}

func TestAProjectIsMadeInTheLocationGivenAndLinked(t *testing.T) {
	c := newClient(t)
	parent := resolved(t, t.TempDir())
	body, _ := json.Marshal(map[string]string{"name": "vault", "parent": parent})
	made := c.ok("POST", "/api/projects", string(body))
	if made["project"] != "vault" || !exists(filepath.Join(parent, "vault", ".brood")) || exists(filepath.Join(c.home, "vault")) {
		t.Errorf("the project should be made in its location and opened: %v", made)
	}
	projects := c.ok("GET", "/api/projects", "")["projects"].([]any)
	if len(projects) != 1 || projects[0].(map[string]any)["path"] != filepath.Join(parent, "vault") || projects[0].(map[string]any)["linked"] != true {
		t.Errorf("got %v", projects)
	}

	home, _ := json.Marshal(map[string]string{"name": "handbook", "parent": c.home})
	c.ok("POST", "/api/projects", string(home))
	if !exists(filepath.Join(c.home, "handbook")) {
		t.Errorf("a location that is the home should make a home project")
	}
}

func TestAProjectLocationThatIsRelativeMissingOrTakenIsRefused(t *testing.T) {
	c := newClient(t)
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

	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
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

	c.ok("POST", "/api/projects", `{"name":"vault"}`)
	other := filepath.Join(t.TempDir(), "vault")
	os.Mkdir(other, 0o755)
	c.refused("POST", "/api/projects/link", linkBody(other), http.StatusConflict)

	inHome := c.ok("POST", "/api/projects/link", linkBody(filepath.Join(c.home, "vault")))
	if inHome["project"] != "vault" {
		t.Errorf("a folder in the home should open as the project it is: %v", inHome)
	}
}

func TestRenamingALinkedProjectLeavesItsFolderAndDeletingRemovesIt(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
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

func TestALinkedProjectWhoseFolderIsGoneIsNotListed(t *testing.T) {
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
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.ok("POST", "/api/projects", `{"name":"research"}`)
	folder := filepath.Join(t.TempDir(), "vault")
	os.Mkdir(folder, 0o755)
	c.ok("POST", "/api/projects/link", linkBody(folder))
	os.RemoveAll(filepath.Join(c.home, "handbook", ".brood"))
	c.ok("POST", "/api/projects/open", `{"name":"handbook"}`)
	for _, project := range []string{filepath.Join(c.home, "handbook"), filepath.Join(c.home, "research"), folder} {
		if info, err := os.Stat(filepath.Join(project, ".brood")); err != nil || !info.IsDir() {
			t.Errorf("%s should hold a .brood folder: %v", project, err)
		}
	}
	if projects := c.ok("GET", "/api/projects", "")["projects"].([]any); len(projects) != 3 {
		t.Errorf("a .brood folder should not be listed as a project: %v", projects)
	}
}

func TestLinkingRefusesTheHomeWhatHoldsItAndWhatIsInsideAProject(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	os.Mkdir(filepath.Join(c.home, "handbook", "repo"), 0o755)
	c.refused("POST", "/api/projects/link", linkBody(c.home), http.StatusBadRequest)
	c.refused("POST", "/api/projects/link", linkBody(filepath.Dir(c.home)), http.StatusBadRequest)
	c.refused("POST", "/api/projects/link", linkBody(filepath.Join(c.home, "handbook", "repo")), http.StatusBadRequest)
}

func TestAFolderInASymlinkedHomeOpensAsItsProject(t *testing.T) {
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	real := resolved(t, t.TempDir())
	link := filepath.Join(t.TempDir(), "home")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	workspace, err := app.New(link, store)
	if err != nil {
		t.Fatal(err)
	}
	c := client{t: t, handler: Routes(workspace, terminal.NewShells(), watch.NewHub(), []string{"http://site.test"}, "test-token"), home: link}
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.ok("POST", "/api/projects", `{"name":"research"}`)
	opened := c.ok("POST", "/api/projects/link", linkBody(filepath.Join(real, "handbook")))
	if opened["project"] != "handbook" || len(opened["recentProjects"].([]any)) != 2 {
		t.Errorf("the home project should open, not be linked: %v", opened)
	}
}

func TestAHomeFolderUnderALinkedNameIsListedOnce(t *testing.T) {
	c := newClient(t)
	folder := filepath.Join(t.TempDir(), "vault")
	os.Mkdir(folder, 0o755)
	c.ok("POST", "/api/projects/link", linkBody(folder))
	os.Mkdir(filepath.Join(c.home, "vault"), 0o755)
	projects := c.ok("GET", "/api/projects", "")["projects"].([]any)
	if len(projects) != 1 || projects[0].(map[string]any)["linked"] != true {
		t.Errorf("the linked project should shadow the home folder: %v", projects)
	}
}

func TestRecasingALinkedProjectOntoAHomeNameIsRefused(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"notes"}`)
	folder := filepath.Join(t.TempDir(), "Notes")
	os.Mkdir(folder, 0o755)
	c.ok("POST", "/api/projects/link", linkBody(folder))
	c.refused("PUT", "/api/projects", `{"from":"Notes","to":"notes"}`, http.StatusConflict)
}

func TestDeletingAllDataForgetsLinkedProjectsButKeepsTheirFolders(t *testing.T) {
	c := newClient(t)
	folder := filepath.Join(t.TempDir(), "vault")
	os.Mkdir(folder, 0o755)
	c.ok("POST", "/api/projects/link", linkBody(folder))
	c.ok("DELETE", "/api/data", "")
	if _, err := os.Stat(folder); err != nil {
		t.Errorf("the linked folder should stay: %v", err)
	}
	if projects := c.ok("GET", "/api/projects", "")["projects"].([]any); len(projects) != 0 {
		t.Errorf("got %v", projects)
	}
}

func TestReposAndDocsChangeTheTree(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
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
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.ok("POST", "/api/repos", `{"name":"api"}`)

	c.ok("PUT", "/api/doc", `{"project":"handbook","root":"repo:api","path":"README.md","text":"# API\n"}`)
	if got := c.ok("GET", "/api/doc?project=handbook&root=repo:api&path=README.md", "")["text"]; got != "# API\n" {
		t.Errorf("got %q", got)
	}

	c.ok("POST", "/api/projects", `{"name":"other"}`)
	c.ok("POST", "/api/repos", `{"name":"api"}`)
	c.ok("PUT", "/api/doc", `{"project":"handbook","root":"repo:api","path":"README.md","text":"typed before the switch\n"}`)
	if body, _ := os.ReadFile(filepath.Join(c.home, "handbook", ".repos", "api", "local", "README.md")); string(body) != "typed before the switch\n" {
		t.Errorf("handbook holds %q", body)
	}
	if body, _ := os.ReadFile(filepath.Join(c.home, "other", ".repos", "api", "local", "README.md")); string(body) == "typed before the switch\n" {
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
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	project := c.ok("GET", "/api/projects", "")["projects"].([]any)[0].(map[string]any)
	if project["name"] != "handbook" || project["path"] != filepath.Join(c.home, "handbook") {
		t.Errorf("got %v", project)
	}
}

func TestDeletingAllDataEmptiesTheHomeAndForgetsEveryProfile(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	c.ok("POST", "/api/repos", `{"name":"api"}`)
	os.WriteFile(filepath.Join(c.home, ".hidden"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(c.home, "loose.txt"), []byte("x"), 0o644)

	after := c.ok("DELETE", "/api/data", "")
	if after["profile"] != nil || after["project"] != nil || len(after["recentProjects"].([]any)) != 0 {
		t.Errorf("got %v", after)
	}
	if profiles := c.ok("GET", "/api/profiles", "")["profiles"].([]any); len(profiles) != 0 {
		t.Errorf("got %v", profiles)
	}
	left, _ := os.ReadDir(c.home)
	if len(left) != 2 || left[0].Name() != ".hidden" || left[1].Name() != "loose.txt" {
		t.Errorf("only the projects should go: %v", left)
	}
}

func TestDeletingAProfileOpensTheNextAndEmptiesTheHome(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"work","color":"#c084fc"}`)
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#22d3ee"}`)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	linked := t.TempDir()
	c.ok("POST", "/api/projects/link", `{"path":"`+linked+`"}`)
	os.WriteFile(filepath.Join(c.home, "loose.txt"), []byte("x"), 0o644)

	after := c.ok("DELETE", "/api/profiles?name=you", "")
	if after["profile"] != "work" || after["project"] != nil || len(after["recentProjects"].([]any)) != 0 {
		t.Errorf("got %v", after)
	}
	if profiles := c.ok("GET", "/api/profiles", "")["profiles"].([]any); len(profiles) != 1 || profiles[0].(map[string]any)["name"] != "work" {
		t.Errorf("got %v", profiles)
	}
	left, _ := os.ReadDir(c.home)
	if len(left) != 1 || left[0].Name() != "loose.txt" {
		t.Errorf("only the projects should go: %v", left)
	}
	if projects := c.ok("GET", "/api/projects", "")["projects"].([]any); len(projects) != 0 {
		t.Errorf("a linked project should be forgotten: %v", projects)
	}
	if _, err := os.Stat(linked); err != nil {
		t.Errorf("a linked folder should stay: %v", err)
	}

	if last := c.ok("DELETE", "/api/profiles?name=work", ""); last["profile"] != nil {
		t.Errorf("got %v", last)
	}
	c.refused("DELETE", "/api/profiles?name=nobody", "", http.StatusNotFound)
}

func TestDeletingAllDataWithTheHomeGoneStillForgetsEveryProfile(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	os.RemoveAll(c.home)
	if after := c.ok("DELETE", "/api/data", ""); after["profile"] != nil || after["project"] != nil {
		t.Errorf("got %v", after)
	}
}

func TestAFailedRemovalLeavesNoProjectOpen(t *testing.T) {
	c := newClient(t)
	c.ok("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	c.ok("POST", "/api/projects", `{"name":"handbook"}`)
	os.Chmod(c.home, 0o555)
	defer os.Chmod(c.home, 0o755)
	status, _ := c.call("DELETE", "/api/data", "")
	if status != http.StatusInternalServerError {
		t.Fatalf("got %d", status)
	}
	if config := c.ok("GET", "/api/config", ""); config["project"] != nil {
		t.Errorf("the config should not name a project that may be half gone: %v", config)
	}
	c.ok("GET", "/api/tree", "")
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
