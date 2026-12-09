package mcp_test

import (
	. "github.com/SwampPear/brood/backend/internal/mcp"

	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/api"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/watch"
)

type tools struct {
	t           *testing.T
	url         string
	projectsDir string
	workspace   *app.Workspace
	repo        string
	session     *sdk.ClientSession
	broker      *a2a.Broker
}

func newTools(t *testing.T) tools {
	t.Helper()
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	broodHome := t.TempDir()
	projectsDir := filepath.Join(broodHome, "you")
	workspace := app.New(store, broodHome)
	if _, err := workspace.CreateProfile(config.Profile{Name: "you", Color: "#c084fc"}); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.CreateProject("p"); err != nil {
		t.Fatal(err)
	}
	if _, err := workspace.CreateRepo(app.RepoCreate{Name: "r"}); err != nil {
		t.Fatal(err)
	}
	shells := terminal.NewShells()
	t.Cleanup(shells.Close)
	broker := a2a.NewBroker(a2a.Hooks{Alive: func(string) bool { return true }, CheckPassphrase: workspace.CheckMotherPassphrase, NudgesOn: workspace.NudgesOn, Nudge: func(string, string) {}})
	broker.File("test-token", a2a.Card{ID: "plain", Profile: "you", Project: "p", Dir: filepath.Join(projectsDir, "p")})
	server := httptest.NewServer(api.Routes(workspace, shells, watch.NewHub(), broker, []string{"http://site.test"}))
	t.Cleanup(server.Close)

	held := tools{t: t, url: server.URL, projectsDir: projectsDir, workspace: workspace, repo: filepath.Join(projectsDir, "p", ".repos", "r"), broker: broker}
	held.session = held.connect("/mcp/test-token/you/p")
	return held
}

func (tools tools) connect(path string) *sdk.ClientSession {
	tools.t.Helper()
	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: tools.url + path, MaxRetries: -1}, nil)
	if err != nil {
		tools.t.Fatal(err)
	}
	tools.t.Cleanup(func() { session.Close() })
	return session
}

// as is these tools as another shell, one filed under token.
func (tools tools) as(token string, card a2a.Card) tools {
	tools.t.Helper()
	card.Profile, card.Project, card.Dir = "you", "p", filepath.Join(tools.projectsDir, "p")
	tools.broker.File(token, card)
	tools.session = tools.connect("/mcp/" + token + "/you/p")
	return tools
}

func (tools tools) call(name string, arguments map[string]any) (string, bool) {
	tools.t.Helper()
	result, err := tools.session.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		tools.t.Fatalf("%s: %v", name, err)
	}
	return result.Content[0].(*sdk.TextContent).Text, result.IsError
}

func (tools tools) ok(name string, arguments map[string]any) string {
	tools.t.Helper()
	text, failed := tools.call(name, arguments)
	if failed {
		tools.t.Fatalf("%s refused: %s", name, text)
	}
	return text
}

func (tools tools) refused(name string, arguments map[string]any, reason string) {
	tools.t.Helper()
	text, failed := tools.call(name, arguments)
	if !failed || !strings.Contains(text, reason) {
		tools.t.Errorf("%s: want a refusal saying %q, got %q (failed %v)", name, reason, text, failed)
	}
}

func (tools tools) onDisk(path string) string {
	body, _ := os.ReadFile(filepath.Join(tools.repo, path))
	return string(body)
}

func TestTheToolsListedAreTheOnesTheBriefNames(t *testing.T) {
	tools := newTools(t)
	listed, err := tools.session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, tool := range listed.Tools {
		names = append(names, tool.Name)
	}
	if !slices.Equal(slices.Sorted(slices.Values(names)), slices.Sorted(slices.Values(ToolNames))) {
		t.Errorf("listed %v, the brief names %v", names, ToolNames)
	}
}

func TestDocumentsAreWrittenReadEditedMovedAndDeleted(t *testing.T) {
	tools := newTools(t)
	r := "repo:r"

	tools.ok("write_doc", map[string]any{"root": r, "path": "notes/plan.md", "text": "# plan\n\nship the sync\n"})
	if tools.onDisk("notes/plan.md") != "# plan\n\nship the sync\n" {
		t.Errorf("on disk: %q", tools.onDisk("notes/plan.md"))
	}
	if read := tools.ok("read_doc", map[string]any{"root": r, "path": "notes/plan.md"}); read != "# plan\n\nship the sync\n" {
		t.Errorf("got %q", read)
	}
	if listed := tools.ok("list_tree", nil); !strings.Contains(listed, "repo:r\n") || !strings.Contains(listed, "  notes/plan.md") {
		t.Errorf("got %q", listed)
	}
	if found := tools.ok("search_docs", map[string]any{"query": "SYNC"}); found != "repo:r notes/plan.md:3: ship the sync" {
		t.Errorf("got %q", found)
	}

	tools.ok("edit_doc", map[string]any{"root": r, "path": "notes/plan.md", "find": "the sync", "replace": "the watcher"})
	if tools.onDisk("notes/plan.md") != "# plan\n\nship the watcher\n" {
		t.Errorf("on disk: %q", tools.onDisk("notes/plan.md"))
	}

	tools.ok("move_doc", map[string]any{"root": r, "from": "notes", "to": "archive"})
	if tools.onDisk("archive/plan.md") == "" {
		t.Error("the move did not land")
	}
	tools.ok("delete_doc", map[string]any{"root": r, "path": "archive"})
	if _, err := os.Stat(filepath.Join(tools.repo, "archive")); !os.IsNotExist(err) {
		t.Errorf("still there: %v", err)
	}
}

func TestAnEditNeedsItsTextExactlyOnce(t *testing.T) {
	tools := newTools(t)
	tools.ok("write_doc", map[string]any{"root": "repo:r", "path": "a.md", "text": "same\nsame\n"})
	tools.refused("edit_doc", map[string]any{"root": "repo:r", "path": "a.md", "find": "absent", "replace": "x"}, "not in a.md")
	tools.refused("edit_doc", map[string]any{"root": "repo:r", "path": "a.md", "find": "same", "replace": "x"}, "2 times")
	if tools.onDisk("a.md") != "same\nsame\n" {
		t.Errorf("a refused edit changed the file: %q", tools.onDisk("a.md"))
	}
}

func TestARefusalComesBackAsTextTheAgentCanActOn(t *testing.T) {
	tools := newTools(t)
	tools.refused("read_doc", map[string]any{"root": "repo:r", "path": "missing.md"}, "missing.md is not here.")
	tools.refused("write_doc", map[string]any{"root": "repo:r", "path": "../out.md", "text": "x"}, "is not a path inside the repo")
	tools.refused("read_doc", map[string]any{"root": "elsewhere", "path": "a.md"}, "is neither the project nor a repo")
	tools.refused("list_tree", map[string]any{"root": "repo:nowhere"}, "there is no repo repo:nowhere in p")
}

func TestADocumentTooLongToHandOverWholeIsRefusedRatherThanCut(t *testing.T) {
	tools := newTools(t)
	long := strings.Repeat("é", 40_000) + "\nthe end\n"
	tools.ok("write_doc", map[string]any{"root": "repo:r", "path": "long.md", "text": long})
	tools.refused("read_doc", map[string]any{"root": "repo:r", "path": "long.md"}, "more than read_doc hands over")
	tools.ok("edit_doc", map[string]any{"root": "repo:r", "path": "long.md", "find": "the end", "replace": "the close"})
	if tools.onDisk("long.md") != strings.Repeat("é", 40_000)+"\nthe close\n" {
		t.Error("the edit did not keep the whole document")
	}
}

func TestTheToolsStayOnTheirShellsProjectWhenTheAppOpensAnother(t *testing.T) {
	tools := newTools(t)
	if _, err := tools.workspace.CreateProject("q"); err != nil {
		t.Fatal(err)
	}
	if _, err := tools.workspace.CreateRepo(app.RepoCreate{Name: "r"}); err != nil {
		t.Fatal(err)
	}

	tools.ok("write_doc", map[string]any{"root": "repo:r", "path": "mine.md", "text": "for p"})
	if tools.onDisk("mine.md") != "for p" {
		t.Errorf("not in p: %q", tools.onDisk("mine.md"))
	}
	if _, err := os.Stat(filepath.Join(tools.projectsDir, "q", ".repos", "r", "mine.md")); !os.IsNotExist(err) {
		t.Errorf("landed in the open project q: %v", err)
	}
	if listed := tools.ok("list_tree", nil); !strings.Contains(listed, "mine.md") {
		t.Errorf("listed another project: %q", listed)
	}
}

func TestTheToolsStayOnTheirShellsProfileWhenTheAppOpensAnotherWithAProjectOfTheSameName(t *testing.T) {
	tools := newTools(t)
	if _, err := tools.workspace.CreateProfile(config.Profile{Name: "work", Color: "#22d3ee"}); err != nil {
		t.Fatal(err)
	}
	if _, err := tools.workspace.CreateProject("p"); err != nil {
		t.Fatal(err)
	}
	if _, err := tools.workspace.CreateRepo(app.RepoCreate{Name: "r"}); err != nil {
		t.Fatal(err)
	}

	tools.ok("write_doc", map[string]any{"root": "repo:r", "path": "mine.md", "text": "for you"})
	if tools.onDisk("mine.md") != "for you" {
		t.Errorf("not in your p: %q", tools.onDisk("mine.md"))
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(tools.projectsDir), "work", "p", ".repos", "r", "mine.md")); !os.IsNotExist(err) {
		t.Errorf("landed in work's p, open in the app: %v", err)
	}
}

func TestTheApiToolCallsAnAllowedRouteAndRefusesTheRest(t *testing.T) {
	tools := newTools(t)
	if answer := tools.ok("api", map[string]any{"method": "GET", "route": "/api/config"}); !strings.Contains(answer, `"project":"p"`) {
		t.Errorf("got %q", answer)
	}
	if answer := tools.ok("api", map[string]any{"method": "GET", "route": "/api/projects"}); !strings.Contains(answer, `"name":"p"`) {
		t.Errorf("got %q", answer)
	}
	tools.refused("api", map[string]any{"method": "POST", "route": "/api/doc", "params": map[string]any{"root": "repo:r", "path": "b.md", "kind": "file"}}, "GET /api/config, GET /api/projects, GET /api/agents")
	tools.refused("api", map[string]any{"method": "DELETE", "route": "/api/repos", "params": map[string]any{"name": "r"}}, "is not a route you can call")
	if _, err := os.Stat(tools.repo); err != nil {
		t.Errorf("a denied route ran: %v", err)
	}
}

func post(t *testing.T, url string, origin string) int {
	t.Helper()
	request, _ := http.NewRequest("POST", url, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")
	if origin != "" {
		request.Header.Set("Origin", origin)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	return response.StatusCode
}

func TestOnlyAnAgentWithTheTokenReachesTheTools(t *testing.T) {
	tools := newTools(t)
	if status := post(t, tools.url+"/mcp/wrong-token/you/p", ""); status != http.StatusNotFound {
		t.Errorf("a wrong token got %d", status)
	}
	if status := post(t, tools.url+"/mcp/test-token/you/p", "http://site.test"); status != http.StatusForbidden {
		t.Errorf("a page got %d", status)
	}
	if status := post(t, tools.url+"/mcp/test-token/you/nowhere", ""); status != http.StatusNotFound {
		t.Errorf("a project that is not there got %d", status)
	}
	if status := post(t, tools.url+"/mcp/test-token/you/p", ""); status != http.StatusOK {
		t.Errorf("an agent got %d", status)
	}
}
