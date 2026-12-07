package api_test

import (
	. "github.com/SwampPear/brood/backend/internal/api"

	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/terminal"
)

type serverFrame struct {
	Type    string `json:"type"`
	Session string `json:"session"`
	Resumed bool   `json:"resumed"`
	Data    string `json:"data"`
}

type terminalServer struct {
	t      *testing.T
	url    string
	home   string
	shells *terminal.Shells
}

func newTerminalServer(t *testing.T) terminalServer {
	t.Helper()
	t.Setenv("SHELL", "/bin/sh")
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	workspace, err := app.New(home, store)
	if err != nil {
		t.Fatal(err)
	}
	shells := terminal.NewShells()
	t.Cleanup(shells.Close)
	server := httptest.NewServer(Routes(workspace, shells, []string{"http://site.test"}))
	t.Cleanup(server.Close)
	return terminalServer{t: t, url: server.URL, home: home, shells: shells}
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

func (server terminalServer) dial(session string) (*websocket.Conn, func() serverFrame) {
	server.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	server.t.Cleanup(cancel)
	socket, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.url, "http")+"/api/terminal?session="+session, &websocket.DialOptions{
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

func TestATerminalNeedsAnOpenProject(t *testing.T) {
	server := newTerminalServer(t)
	if response := server.do("GET", "/api/terminal?session=tab", ""); response.StatusCode != http.StatusNotFound {
		t.Errorf("got %d", response.StatusCode)
	}
}

func TestATerminalOpensInTheProjectAndComesBackAfterTheSocketCloses(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", `{"name":"p"}`)

	socket, next := server.dial("tab")
	if ready := next(); ready.Type != "ready" || ready.Session != "tab" || ready.Resumed {
		t.Fatalf("first frame %+v", ready)
	}
	typeInto(t, socket, "pwd\n")
	readUntil(t, next, filepath.Join(server.home, "p"))
	socket.Close(websocket.StatusNormalClosure, "")

	_, again := server.dial("tab")
	if ready := again(); !ready.Resumed {
		t.Fatalf("reconnect %+v", ready)
	}
	if backlog := again(); !strings.Contains(backlog.Data, filepath.Join(server.home, "p")) {
		t.Errorf("backlog %q", backlog.Data)
	}
}

func TestClosingATerminalEndsItsShell(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/projects", `{"name":"p"}`)
	_, next := server.dial("tab")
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
	server.do("POST", "/api/projects", `{"name":"p"}`)
	_, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(server.url, "http")+"/api/terminal?session=tab", &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": {"http://elsewhere.test"}},
	})
	if err == nil {
		t.Error("a foreign origin was let in")
	}
}
