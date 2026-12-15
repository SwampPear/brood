package api_test

import (
	. "github.com/SwampPear/brood/backend/internal/api"

	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/watch"
)

type serverFrame struct {
	Type    string `json:"type"`
	Session string `json:"session"`
	Resumed bool   `json:"resumed"`
	Data    string `json:"data"`
}

type terminalServer struct {
	t           *testing.T
	url         string
	projectsDir string
	shells      *terminal.Shells
	workspace   *app.Workspace
	events      *watch.Hub
	broker      *a2a.Broker
}

func brokerOf(workspace *app.Workspace, shells *terminal.Shells) *a2a.Broker {
	return a2a.NewBroker(a2a.Hooks{Alive: shells.Holds, NudgesOn: workspace.NudgesOn, Nudge: shells.Nudge})
}

func routesOf(workspace *app.Workspace, shells *terminal.Shells, userDataDir string) http.Handler {
	events, broker := watch.NewHub(), brokerOf(workspace, shells)
	agents := NewAgents(workspace, shells, broker, events, "http://127.0.0.1")
	return Routes(workspace, shells, events, broker, agents, NewAutomations(agents, events, userDataDir), []string{"http://site.test"}, userDataDir)
}

func newTerminalServer(t *testing.T) terminalServer {
	t.Helper()
	t.Setenv("SHELL", "/bin/sh")
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	workspace := app.New(store)
	if _, err := workspace.CreateProfile(config.Profile{Name: "you", Color: "#c084fc"}); err != nil {
		t.Fatal(err)
	}
	shells := terminal.NewShells()
	t.Cleanup(shells.Close)
	events := watch.NewHub()
	broker := brokerOf(workspace, shells)
	PublishTerminalStates(shells, events)
	agents := NewAgents(workspace, shells, broker, events, "http://127.0.0.1")
	userDataDir := t.TempDir()
	server := httptest.NewServer(Routes(workspace, shells, events, broker, agents, NewAutomations(agents, events, userDataDir), []string{"http://site.test"}, userDataDir))
	t.Cleanup(server.Close)
	return terminalServer{t: t, url: server.URL, projectsDir: resolved(t, t.TempDir()), shells: shells, workspace: workspace, events: events, broker: broker}
}

func (server terminalServer) newProject(name string) string {
	return newProjectIn(server.projectsDir, name)
}

func (server terminalServer) do(method, path, body string) *http.Response {
	server.t.Helper()
	request, _ := http.NewRequest(method, server.url+path, strings.NewReader(body))
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		server.t.Fatal(err)
	}
	return response
}

func (server terminalServer) socketURL(session, project string) string {
	return "ws" + strings.TrimPrefix(server.url, "http") + "/api/terminal?session=" + session + "&project=" + project
}

func (server terminalServer) dial(session, project string) (*websocket.Conn, func() serverFrame) {
	server.t.Helper()
	return server.dialURL(server.socketURL(session, project))
}

func (server terminalServer) dialTerminalAgent(session, project, terminalAgent string) (*websocket.Conn, func() serverFrame) {
	server.t.Helper()
	return server.dialURL(server.socketURL(session, project) + "&terminalAgent=" + terminalAgent)
}

func (server terminalServer) dialURL(url string) (*websocket.Conn, func() serverFrame) {
	server.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	server.t.Cleanup(cancel)
	socket, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": {"http://site.test"}},
	})
	if err != nil {
		server.t.Fatal(err)
	}
	server.t.Cleanup(func() { socket.CloseNow() })
	return socket, func() serverFrame {
		server.t.Helper()
		_, body, err := socket.Read(ctx)
		if err != nil {
			server.t.Fatal(err)
		}
		var frame serverFrame
		json.Unmarshal(body, &frame)
		return frame
	}
}

func readUntil(t *testing.T, next func() serverFrame, want string) string {
	t.Helper()
	said := ""
	for !strings.Contains(said, want) {
		said += next().Data
	}
	return said
}

func typeInto(t *testing.T, socket *websocket.Conn, line string) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"type": "input", "data": line})
	if err := socket.Write(context.Background(), websocket.MessageText, body); err != nil {
		t.Fatal(err)
	}
}

func closeStatusOf(t *testing.T, socket *websocket.Conn) websocket.StatusCode {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		if _, _, err := socket.Read(ctx); err != nil {
			return websocket.CloseStatus(err)
		}
	}
}

func TestANewShellNeedsAProjectThatIsThere(t *testing.T) {
	server := newTerminalServer(t)
	socket, _ := server.dial("tab", "nowhere")
	if status := closeStatusOf(t, socket); status != 4004 {
		t.Errorf("closed with %d", status)
	}
	if server.shells.Count() != 0 {
		t.Errorf("%d shells were started", server.shells.Count())
	}
}

func TestARefusalTooLongForACloseFrameStillSaysNotToReconnect(t *testing.T) {
	server := newTerminalServer(t)
	socket, _ := server.dial("tab", strings.Repeat("é", 100))
	if status := closeStatusOf(t, socket); status != 4004 {
		t.Errorf("closed with %d", status)
	}
}

func TestANewShellOpensInItsOwnProjectWhileAnotherIsOpen(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	server.do("POST", "/api/projects", server.newProject("q"))

	socket, next := server.dial("tab", "p")
	next()
	typeInto(t, socket, "pwd\n")
	readUntil(t, next, filepath.Join(server.projectsDir, "p"))
}

func TestANewShellOpensInTheWorktreeItsRootNamesAndItsBriefSaysSo(t *testing.T) {
	withGitIdentity(t, identity)
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	server.do("POST", "/api/repos", `{"name":"api","git":"local"}`)
	server.do("POST", "/api/branches", `{"root":"repo:api","name":"feature"}`)
	worktree := filepath.Join(server.projectsDir, "p", ".brood", "worktrees", "api", "feature")

	socket, next := server.dialURL(server.socketURL("tab", "p") + "&root=repo:api:feature")
	next()
	typeInto(t, socket, "pwd; printf '%s\\n' \"$BROOD_BRIEF\" | grep -c 'cwd  *"+worktree+"$'\n")
	readUntil(t, next, worktree+"\r\n1")
}

func TestANewShellNeedsARootThatIsThere(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))

	socket, _ := server.dialURL(server.socketURL("tab", "p") + "&root=repo:api:nowhere")
	if status := closeStatusOf(t, socket); status != 4004 {
		t.Errorf("closed with %d", status)
	}
	if server.shells.Count() != 0 {
		t.Errorf("%d shells were started", server.shells.Count())
	}
}

func TestARunningShellIsReachedAfterItsProjectIsRenamed(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	first, next := server.dial("tab", "p")
	next()
	first.Close(websocket.StatusNormalClosure, "")
	server.do("PUT", "/api/projects", `{"from":"p","to":"renamed"}`)

	_, again := server.dial("tab", "p")
	if ready := again(); ready.Type != "ready" || !ready.Resumed {
		t.Errorf("reattach %+v", ready)
	}
}

func TestASecondSocketTakesTheShellAndTheFirstIsToldNotToComeBack(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	first, next := server.dial("tab", "p")
	next()

	_, again := server.dial("tab", "p")
	again()
	if status := closeStatusOf(t, first); status != 4000 {
		t.Errorf("first socket closed with %d", status)
	}
}

func TestClosingATerminalTellsItsSocketTheShellEnded(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	socket, next := server.dial("tab", "p")
	next()

	server.do("DELETE", "/api/terminal?session=tab", "")
	if status := closeStatusOf(t, socket); status != 4001 {
		t.Errorf("closed with %d", status)
	}
}

func TestTheServerAnswersOnlyToALoopbackHost(t *testing.T) {
	server := newTerminalServer(t)
	request, _ := http.NewRequest("GET", server.url+"/api/config", nil)
	request.Host = "rebound.example:4242"
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusForbidden {
		t.Errorf("a foreign host got %d", response.StatusCode)
	}
	for _, host := range []string{"localhost", "127.0.0.1"} {
		request, _ := http.NewRequest("GET", server.url+"/api/config", nil)
		request.Host = host + ":4242"
		if response, err := http.DefaultClient.Do(request); err != nil || response.StatusCode != http.StatusOK {
			t.Errorf("%s was refused: %v", host, err)
		}
	}
}

func TestATerminalRefusesAPageFromTheServersOwnHost(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	_, _, err := websocket.Dial(context.Background(), server.socketURL("tab", "p"), &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": {server.url}},
	})
	if err == nil {
		t.Error("the server's own origin was let in")
	}
}

func TestATerminalOpensInTheProjectAndComesBackAfterTheSocketCloses(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))

	socket, next := server.dial("tab", "p")
	if ready := next(); ready.Type != "ready" || ready.Session != "tab" || ready.Resumed {
		t.Fatalf("first frame %+v", ready)
	}
	typeInto(t, socket, "pwd\n")
	readUntil(t, next, filepath.Join(server.projectsDir, "p"))
	socket.Close(websocket.StatusNormalClosure, "")

	_, again := server.dial("tab", "p")
	if ready := again(); !ready.Resumed {
		t.Fatalf("reconnect %+v", ready)
	}
	if backlog := again(); !strings.Contains(backlog.Data, filepath.Join(server.projectsDir, "p")) {
		t.Errorf("backlog %q", backlog.Data)
	}
}

func TestClosingATerminalEndsItsShell(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	_, next := server.dial("tab", "p")
	next()

	var answer map[string]bool
	json.NewDecoder(server.do("DELETE", "/api/terminal?session=tab", "").Body).Decode(&answer)
	if !answer["closed"] || server.shells.Count() != 0 {
		t.Errorf("answer %v, %d shells left", answer, server.shells.Count())
	}
	if response := server.do("DELETE", "/api/terminal", ""); response.StatusCode != http.StatusBadRequest {
		t.Errorf("no session got %d", response.StatusCode)
	}
}

func TestATerminalRefusesAnOriginItDoesNotServe(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	_, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(server.url, "http")+"/api/terminal?session=tab&project=p", &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": {"http://elsewhere.test"}},
	})
	if err == nil {
		t.Error("a foreign origin was let in")
	}
}

func TestATerminalAgentTabTypesTheProfilesLineIntoItsNewShell(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	server.do("PUT", "/api/profiles", `{"from":"you","terminalAgentCommands":{"claude":"echo agent-$((40+2))"}}`)
	server.do("POST", "/api/projects", server.newProject("p"))

	_, next := server.dialTerminalAgent("tab", "p", "claude")
	next()
	readUntil(t, next, "agent-42")
}

func TestATerminalAgentWithNoLineOfItsOwnRunsItsDefault(t *testing.T) {
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "codex"), []byte("#!/bin/sh\necho \"fake-codex $*\"\n"), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	server := newTerminalServer(t)
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	server.do("POST", "/api/projects", server.newProject("p"))

	_, next := server.dialTerminalAgent("tab", "p", "codex")
	next()
	readUntil(t, next, "fake-codex --yolo")
}

func TestAnUnknownTerminalAgentOpensNoShell(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	server.do("POST", "/api/projects", server.newProject("p"))

	socket, _ := server.dialTerminalAgent("tab", "p", "nobody")
	if status := closeStatusOf(t, socket); status != 4004 {
		t.Errorf("closed with %d", status)
	}
	if server.shells.Count() != 0 {
		t.Errorf("%d shells were started", server.shells.Count())
	}
}

func TestAShellThatRingsIsListedAsWaitingAndTheEventsSocketSaysSo(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	events, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.url, "http")+"/api/events", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"http://site.test"}}})
	if err != nil {
		t.Fatal(err)
	}
	defer events.CloseNow()

	socket, next := server.dial("tab", "p")
	next()
	typeInto(t, socket, "sleep 0.5; printf 'ring\\007\\n'\n")
	for {
		_, body, err := events.Read(ctx)
		if err != nil {
			t.Fatal("the events socket never said the shell is waiting")
		}
		if string(body) == `{"type":"terminal","session":"tab","state":"waiting"}` {
			break
		}
	}

	var listed map[string][]map[string]string
	json.NewDecoder(server.do("GET", "/api/terminals", "").Body).Decode(&listed)
	if len(listed["terminals"]) != 1 || listed["terminals"][0]["session"] != "tab" || listed["terminals"][0]["state"] != "waiting" {
		t.Errorf("listed %v", listed)
	}
}

func TestAWatchedShellShowsWhatItSaysAndTakesNoTyping(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	if err := server.shells.Start(terminal.Request{Session: "run", Dir: server.projectsDir, TypeOnceSettled: "echo said-$((40+2))"}); err != nil {
		t.Fatal(err)
	}

	watching, watched := server.dialURL(server.socketURL("run", "p") + "&watch=1&cols=80&rows=24")
	if ready := watched(); ready.Type != "ready" || !ready.Resumed {
		t.Fatalf("watching answered %+v", ready)
	}
	readUntil(t, watched, "said-42")
	typeInto(t, watching, "echo typed-$((50+5))\n")
	server.shells.Write("run", "echo done-$((60+6))\n")
	if said := readUntil(t, watched, "done-66"); strings.Contains(said, "typed-55") {
		t.Errorf("the watcher typed into the shell: %q", said)
	}
}

func TestAShellAPageOpenedIsNotWatchedAndStaysWithItsPage(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	socket, next := server.dial("tab", "p")
	next()

	watching, _ := server.dialURL(server.socketURL("tab", "p") + "&watch=1")
	if status := closeStatusOf(t, watching); status != 4001 {
		t.Errorf("watching it closed with %d", status)
	}
	typeInto(t, socket, "echo still-$((70+7))\n")
	readUntil(t, next, "still-77")
}

func TestAShellBroodStartedIsStillShownToAWatcherWhoComesAfterItEnded(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	if err := server.shells.Start(terminal.Request{Session: "run", Dir: server.projectsDir, TypeOnceSettled: "echo said-$((40+2))"}); err != nil {
		t.Fatal(err)
	}
	_, watched := server.dialURL(server.socketURL("run", "p") + "&watch=1")
	watched()
	readUntil(t, watched, "said-42")
	server.shells.Finish("run")

	late, after := server.dialURL(server.socketURL("run", "p") + "&watch=1")
	if ready := after(); ready.Type != "ready" {
		t.Fatalf("watching it late answered %+v", ready)
	}
	readUntil(t, after, "said-42")
	if status := closeStatusOf(t, late); status != 4001 {
		t.Errorf("closed with %d", status)
	}
}

func TestWatchingAShellThatIsGoneMakesNone(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", server.newProject("p"))
	socket, _ := server.dialURL(server.socketURL("gone", "p") + "&watch=1")
	if status := closeStatusOf(t, socket); status != 4001 {
		t.Errorf("closed with %d", status)
	}
	if server.shells.Holds("gone") {
		t.Error("watching made a shell")
	}
}
