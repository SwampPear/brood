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
)

func TestTheTreeWatchSaysWhenAFileAppearsOnDisk(t *testing.T) {
	server := newTerminalServer(t)
	server.do("POST", "/api/profiles", `{"name":"you","color":"#c084fc"}`)
	server.do("POST", "/api/projects", `{"name":"p"}`)
	server.do("POST", "/api/repos", `{"name":"r"}`)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(server.url, "http") + "/api/tree/watch"
	socket, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"http://site.test"}}})
	if err != nil {
		t.Fatal(err)
	}
	defer socket.CloseNow()

	said := make(chan string, 1)
	go func() {
		_, body, _ := socket.Read(ctx)
		said <- string(body)
	}()
	for made := 0; ; made++ {
		os.WriteFile(filepath.Join(server.home, "p", "r", "made-outside-"+strconv.Itoa(made)+".md"), nil, 0o644)
		select {
		case body := <-said:
			if body != `{"type":"changed"}` {
				t.Errorf("got %q", body)
			}
			return
		case <-ctx.Done():
			t.Fatal("the watch never said the tree changed")
		case <-time.After(300 * time.Millisecond):
		}
	}
}

func TestTheTreeWatchRefusesAnOriginItDoesNotServe(t *testing.T) {
	server := newTerminalServer(t)
	response := server.do("GET", "/api/tree/watch", "")
	if response.StatusCode != http.StatusForbidden {
		t.Errorf("got %d", response.StatusCode)
	}
}
