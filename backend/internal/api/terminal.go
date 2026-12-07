package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/coder/websocket"

	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/terminal"
)

// pane adapts one socket to the shell it watches.
type pane struct {
	socket *websocket.Conn
	ctx    context.Context

	mutex  sync.Mutex
	closed bool
	// Output arriving between attaching and the backlog being written waits here: written first, the replayed screen would repaint over it.
	holding bool
	held    []string
}

func (pane *pane) send(message any) {
	pane.mutex.Lock()
	defer pane.mutex.Unlock()
	pane.write(message)
}

// write is called with the mutex held, so frames go out in the order they were said.
func (pane *pane) write(message any) {
	if pane.closed {
		return
	}
	body, err := json.Marshal(message)
	if err != nil {
		return
	}
	pane.socket.Write(pane.ctx, websocket.MessageText, body)
}

func output(data string) map[string]any {
	return map[string]any{"type": "output", "data": data}
}

func (pane *pane) Output(data string) {
	pane.mutex.Lock()
	defer pane.mutex.Unlock()
	if pane.holding {
		pane.held = append(pane.held, data)
		return
	}
	pane.write(output(data))
}

func (pane *pane) resume(missed string) {
	pane.mutex.Lock()
	defer pane.mutex.Unlock()
	if missed != "" {
		pane.write(output(missed))
	}
	for _, data := range pane.held {
		pane.write(output(data))
	}
	pane.held = nil
	pane.holding = false
}

func (pane *pane) Exit(code int) {
	pane.send(map[string]any{"type": "exit", "code": code})
}

func (pane *pane) Close() {
	pane.mutex.Lock()
	if pane.closed {
		pane.mutex.Unlock()
		return
	}
	pane.closed = true
	pane.mutex.Unlock()
	// The close handshake waits up to five seconds for the peer, and a shell being finished should not wait on it.
	go pane.socket.Close(websocket.StatusNormalClosure, "")
}

type terminalFrame struct {
	Type string `json:"type"`
	Data string `json:"data"`
	Cols int    `json:"cols"`
	Rows int    `json:"rows"`
}

func hostsOf(origins []string) []string {
	hosts := make([]string, 0, len(origins))
	for _, origin := range origins {
		if _, host, found := strings.Cut(origin, "://"); found {
			hosts = append(hosts, host)
		}
	}
	return hosts
}

func wholeNumber(field string) int {
	value, _ := strconv.Atoi(field)
	return value
}

// terminalSocket attaches a socket to the shell it names. Closing the socket only detaches: ending a shell is said with DELETE /api/terminal.
func terminalSocket(workspace *app.Workspace, shells *terminal.Shells, webOrigins []string) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		dir, err := workspace.ProjectDir()
		if err != nil {
			writeFailure(writer, err)
			return
		}
		socket, err := websocket.Accept(writer, request, &websocket.AcceptOptions{OriginPatterns: hostsOf(webOrigins)})
		if err != nil {
			return
		}
		// The shell outlives this request, so its writes cannot use the request's context.
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		query := request.URL.Query()
		watcher := &pane{socket: socket, ctx: ctx, holding: true}
		id, resumed, missed := shells.Attach(watcher, terminal.Request{
			Session: query.Get("session"),
			Dir:     dir,
			Cols:    wholeNumber(query.Get("cols")),
			Rows:    wholeNumber(query.Get("rows")),
		})
		watcher.send(map[string]any{"type": "ready", "session": id, "resumed": resumed})
		watcher.resume(missed)

		for {
			kind, body, err := socket.Read(request.Context())
			if err != nil {
				shells.Detach(id, watcher)
				return
			}
			var frame terminalFrame
			if kind != websocket.MessageText || json.Unmarshal(body, &frame) != nil {
				continue
			}
			switch frame.Type {
			case "input":
				shells.Write(id, frame.Data)
			case "resize":
				shells.Resize(id, frame.Cols, frame.Rows)
			}
		}
	}
}
