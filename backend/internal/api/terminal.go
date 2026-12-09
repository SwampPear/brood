package api

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"sync"

	"github.com/coder/websocket"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/brief"
	"github.com/SwampPear/brood/backend/internal/terminal"
)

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

// Close codes in the application range tell the page not to reconnect. A plain close, from a server stopping, asks it to come back.
const (
	closeTaken   websocket.StatusCode = 4000
	closeEnded   websocket.StatusCode = 4001
	closeRefused websocket.StatusCode = 4004
)

var closeFor = map[terminal.Departure]websocket.StatusCode{
	terminal.Taken:    closeTaken,
	terminal.Ended:    closeEnded,
	terminal.Stopping: websocket.StatusGoingAway,
	terminal.Exited:   websocket.StatusNormalClosure,
}

func (pane *pane) Close(why terminal.Departure) {
	pane.mutex.Lock()
	if pane.closed {
		pane.mutex.Unlock()
		return
	}
	pane.closed = true
	pane.mutex.Unlock()
	// The close handshake waits up to five seconds for the peer, and a shell being finished should not wait on it.
	go pane.socket.Close(closeFor[why], "")
}

type terminalFrame struct {
	Type string `json:"type"`
	Data string `json:"data"`
	Cols int    `json:"cols"`
	Rows int    `json:"rows"`
}

func wholeNumber(field string) int {
	value, _ := strconv.Atoi(field)
	return value
}

type newShell struct {
	dir          string
	agentCommand string
	env          map[string]string
	// token is the one the shell's MCP URL carries, and card what it files under once the shell is made.
	token string
	card  a2a.Card
}

// newShellIn is where a new shell starts: in its project's folder, as the open profile knows it. Mother runs as the agent the profile chose for it, and only while the server holds its passphrase.
func newShellIn(workspace *app.Workspace, request *http.Request) (newShell, error) {
	query := request.URL.Query()
	project, agent, mother := query.Get("project"), query.Get("agent"), query.Get("mother") == "1"
	profile, err := app.OpenProfileOf(workspace.Store.Config())
	if err != nil {
		return newShell{}, err
	}
	dir, err := workspace.ProjectDirIn(profile, project)
	if err != nil {
		return newShell{}, err
	}
	passphrase := ""
	if mother {
		if agent, passphrase, err = workspace.MotherOf(profile); err != nil {
			return newShell{}, err
		}
	}
	command, err := workspace.AgentCommand(agent)
	if err != nil {
		return newShell{}, err
	}
	part := partOf(agent, command, mother)
	if mother && part != brief.Mother {
		return newShell{}, apperr.Invalidf("Mother needs %s's default line: put it back on its default in Settings.", agent)
	}
	card := a2a.Card{Profile: profile, Project: project, Dir: dir}
	if part != brief.Alone {
		card.Agent = agent
	}
	token := rand.Text()
	place := shellPlace{apiURL: "http://" + request.Host, token: token, profile: profile, project: project, dir: dir}
	return newShell{dir: dir, agentCommand: command, env: shellEnv(workspace, place, part, passphrase), token: token, card: card}, nil
}

// terminalSocket attaches a socket to the shell it names. Closing the socket only detaches: ending a shell is said with DELETE /api/terminal.
func terminalSocket(workspace *app.Workspace, shells *terminal.Shells, broker *a2a.Broker, webOrigins []string) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		// The library also lets in an origin naming the server's own host, and nothing the server answers on is a page to come from.
		if !slices.Contains(webOrigins, request.Header.Get("Origin")) {
			write(writer, http.StatusForbidden, map[string]string{"error": "This origin cannot open a terminal."})
			return
		}
		socket, err := websocket.Accept(writer, request, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		query := request.URL.Query()
		session := query.Get("session")
		// A shell already running answers whatever became of its project and its agent since; only a new one needs them.
		opening, err := newShellIn(workspace, request)
		if err != nil && !shells.Holds(session) {
			socket.Close(closeRefused, err.Error())
			return
		}
		// The shell outlives this request, so its writes cannot use the request's context.
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		watcher := &pane{socket: socket, ctx: ctx, holding: true}
		id, resumed, missed := shells.Attach(watcher, terminal.Request{
			Session:      session,
			Dir:          opening.dir,
			Cols:         wholeNumber(query.Get("cols")),
			Rows:         wholeNumber(query.Get("rows")),
			AgentCommand: opening.agentCommand,
			Env:          opening.env,
			Dark:         query.Get("scheme") == "dark",
		})
		if !resumed {
			opening.card.ID = id
			broker.File(opening.token, opening.card)
		}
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
