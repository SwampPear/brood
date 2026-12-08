package api_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/SwampPear/brood/backend/internal/watch"
)

func TestTheEventsSocketSaysWhenAFileAppearsOnDisk(t *testing.T) {
	server := newTerminalServer(t)
	watcher := watch.Start(server.events, func() watch.Target {
		project, checkouts := server.workspace.Watched()
		return watch.Target{Project: project, Checkouts: checkouts}
	})
	t.Cleanup(watcher.Close)
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	server.do("POST", "/api/projects", server.newProject("p"))
	server.do("POST", "/api/repos", `{"name":"r"}`)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(server.url, "http") + "/api/events"
	socket, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"http://site.test"}}})
	if err != nil {
		t.Fatal(err)
	}
	defer socket.CloseNow()

	said := make(chan string, 1)
	go func() {
		for {
			_, body, err := socket.Read(ctx)
			if err != nil || string(body) != `{"type":"tree","root":"project"}` {
				said <- string(body)
				return
			}
		}
	}()
	for made := 0; ; made++ {
		os.WriteFile(filepath.Join(server.projectsDir, "p", ".repos", "r", "local", "made-outside-"+strconv.Itoa(made)+".md"), nil, 0o644)
		select {
		case body := <-said:
			if body != `{"type":"tree","root":"repo:r"}` {
				t.Errorf("got %q", body)
			}
			return
		case <-ctx.Done():
			t.Fatal("the watch never said the tree changed")
		case <-time.After(300 * time.Millisecond):
		}
	}
}

func TestTheEventsSocketRefusesAnOriginItDoesNotServe(t *testing.T) {
	server := newTerminalServer(t)
	response := server.do("GET", "/api/events", "")
	if response.StatusCode != http.StatusForbidden {
		t.Errorf("got %d", response.StatusCode)
	}
}
