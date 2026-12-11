package api_test

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/coder/websocket"

	. "github.com/SwampPear/brood/backend/internal/api"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/watch"
)

func siteFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range map[string]string{"index.html": "home page", "settings.html": "settings page", "_next/app.js": "script"} {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func getFrom(handler http.Handler, target string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder
}

func TestSiteServesPagesAndFilesAndLeavesTheApiToItsRoutes(t *testing.T) {
	handler := ServingSite(siteFolder(t), newClient(t).handler)
	for target, want := range map[string]string{
		"http://127.0.0.1:4242/":                "home page",
		"http://127.0.0.1:4242/settings":        "settings page",
		"http://127.0.0.1:4242/_next/app.js":    "script",
		"http://127.0.0.1:4242/api/health":      "{\"ok\":true}\n",
		"http://127.0.0.1:4242/../../etc/hosts": "",
	} {
		recorder := getFrom(handler, target)
		if want == "" {
			if recorder.Code == http.StatusOK {
				t.Errorf("%s: answered 200", target)
			}
		} else if recorder.Code != http.StatusOK || recorder.Body.String() != want {
			t.Errorf("%s: got %d %q, want %q", target, recorder.Code, recorder.Body.String(), want)
		}
	}
}

func TestSiteAnswersOnlyToLoopback(t *testing.T) {
	if recorder := getFrom(ServingSite(siteFolder(t), newClient(t).handler), "http://evil.test/"); recorder.Code != http.StatusForbidden {
		t.Errorf("got %d, want 403", recorder.Code)
	}
}

func TestSiteSocketsAcceptTheServersOwnAddressUnderEitherName(t *testing.T) {
	store, err := config.Open(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	probe.Close()
	workspace, shells := app.New(store), terminal.NewShells()
	server, err := Start(Options{Port: port, SiteDir: siteFolder(t), Workspace: workspace, Shells: shells, Broker: brokerOf(workspace, shells), Events: watch.NewHub()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Close(context.Background()) })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, name := range []string{"127.0.0.1", "localhost"} {
		socket, _, err := websocket.Dial(ctx, "ws://"+net.JoinHostPort("127.0.0.1", strconv.Itoa(port))+"/api/events", &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"http://" + net.JoinHostPort(name, strconv.Itoa(port))}}})
		if err != nil {
			t.Errorf("origin on %s: %v", name, err)
			continue
		}
		socket.Close(websocket.StatusNormalClosure, "")
	}
}
