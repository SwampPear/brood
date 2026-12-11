package api

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/coder/websocket"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/apperr"
	broodcontext "github.com/SwampPear/brood/backend/internal/context"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/watch"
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

// RFC 6455 caps a close frame's reason at 123 bytes, and a socket closed with a longer one is dropped without its code.
const closeReasonBytes = 123

func closeReason(message string) string {
	if len(message) <= closeReasonBytes {
		return message
	}
	cut := closeReasonBytes
	for cut > 0 && !utf8.RuneStart(message[cut]) {
		cut--
	}
	return message[:cut]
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

// PublishTerminalStates puts every change of a shell's state on the events socket.
func PublishTerminalStates(shells *terminal.Shells, events *watch.Hub) {
	shells.OnStateChange(func(session string, state terminal.State) {
		events.Publish(watch.Event{Type: "terminal", Session: session, State: string(state)})
	})
}

type terminalState struct {
	Session string         `json:"session"`
	State   terminal.State `json:"state"`
}

func terminalStates(shells *terminal.Shells) []terminalState {
	states := []terminalState{}
	for session, state := range shells.States() {
		states = append(states, terminalState{Session: session, State: state})
	}
	slices.SortFunc(states, func(a, b terminalState) int { return strings.Compare(a.Session, b.Session) })
	return states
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
	dir                  string
	terminalAgentCommand string
	env                  map[string]string
	// token is the one the shell's MCP URL carries, and card what it files under once the shell is made.
	token string
	card  a2a.Card
}

// shellAsk is what a new shell is asked for: an agent, or none for a plain shell, in a root of a project, as mother or with a task to start on.
type shellAsk struct {
	project       string
	terminalAgent string
	root          string
	mother        bool
	// model is the model the agent starts on, and empty for its own.
	model string
	task  string
	// event is what started an automation's run, as JSON, handed to its agent in BROOD_EVENT.
	event  string
	apiURL string
}

func askOf(request *http.Request) shellAsk {
	query := request.URL.Query()
	return shellAsk{project: query.Get("project"), terminalAgent: query.Get("agent"), root: query.Get("root"), mother: query.Get("mother") == "1", apiURL: "http://" + request.Host}
}

// newShellFor is where a new shell starts: in the folder of the root it names in its project, and the project's own folder when it names none.
func newShellFor(workspace *app.Workspace, ask shellAsk) (newShell, error) {
	project, terminalAgent, root, mother := ask.project, ask.terminalAgent, ask.root, ask.mother
	if root == "" {
		root = app.ProjectRoot
	}
	projectDir, err := workspace.ProjectDirOf(project)
	if err != nil {
		return newShell{}, err
	}
	dir, err := workspace.RootDirOf(project, root)
	if err != nil {
		return newShell{}, apperr.NotFoundf("%s has no folder to open a shell in.", root)
	}
	profile := ""
	if open := workspace.Store.Config().Profile; open != nil {
		profile = *open
	}
	passphrase := ""
	if mother {
		if terminalAgent, passphrase, err = workspace.MotherOf(profile); err != nil {
			return newShell{}, err
		}
	}
	command, err := workspace.TerminalAgentCommand(terminalAgent)
	if err != nil {
		return newShell{}, err
	}
	part := partOf(terminalAgent, command, mother)
	if mother && part != broodcontext.Mother {
		return newShell{}, apperr.Invalidf("Mother needs %s's default line: put it back on its default in Settings.", terminalAgent)
	}
	card := a2a.Card{Profile: profile, Project: project, Dir: projectDir}
	if part != broodcontext.Alone {
		card.TerminalAgent = terminalAgent
	}
	token := rand.Text()
	place := shellPlace{apiURL: ask.apiURL, token: token, project: project, projectDir: projectDir, cwd: dir, unattended: ask.task != ""}
	env := shellEnv(workspace, place, surfaceOf(terminalAgent, command), part, passphrase)
	if ask.model != "" {
		command = withModel(command, env, ask.model)
	}
	if ask.task != "" {
		command = withTask(command, env, ask.task)
	}
	if ask.event != "" {
		env["BROOD_EVENT"] = ask.event
	}
	return newShell{dir: dir, terminalAgentCommand: command, env: env, token: token, card: card}, nil
}

// withModel starts an agent on a model, in BROOD_MODEL: where the line names it, else as --model put after the line, which claude, codex and muse all take.
func withModel(command string, env map[string]string, model string) string {
	env["BROOD_MODEL"] = model
	if strings.Contains(command, "BROOD_MODEL") {
		return command
	}
	return command + ` --model "$BROOD_MODEL"`
}

// withTask hands an agent its task as its first message, in BROOD_TASK: where the line names it, else after the brief of a line whose first message is Muse's brief, else put after the line as its prompt, behind -- so a task that starts with a dash is not taken for an option.
func withTask(command string, env map[string]string, task string) string {
	env["BROOD_TASK"] = task
	switch {
	case strings.Contains(command, "BROOD_TASK"):
		return command
	case strings.Contains(command, "BROOD_BRIEF_MUSE"):
		env["BROOD_BRIEF_MUSE"] += "\n\n" + task
		return command
	}
	return command + ` -- "$BROOD_TASK"`
}

// watchShell shows a socket a running shell brood started, such as an automation's, without letting it type: it is sized to the page watching, and what the socket sends as input is dropped. A shell that is gone is said to have ended, after what it had said when that is still kept, and none is made in its place.
func watchShell(request *http.Request, socket *websocket.Conn, shells *terminal.Shells, session string) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	watcher := &pane{socket: socket, ctx: ctx, holding: true}
	missed, found := shells.Watch(watcher, session)
	if !found {
		if said, kept := shells.Said(session); kept {
			watcher.send(map[string]any{"type": "ready", "session": session, "resumed": true})
			watcher.resume(said)
		}
		socket.Close(closeEnded, "")
		return
	}
	query := request.URL.Query()
	shells.Resize(session, wholeNumber(query.Get("cols")), wholeNumber(query.Get("rows")))
	watcher.send(map[string]any{"type": "ready", "session": session, "resumed": true})
	watcher.resume(missed)
	for {
		kind, body, err := socket.Read(request.Context())
		if err != nil {
			shells.Unwatch(session, watcher)
			return
		}
		var frame terminalFrame
		if kind == websocket.MessageText && json.Unmarshal(body, &frame) == nil && frame.Type == "resize" {
			shells.Resize(session, frame.Cols, frame.Rows)
		}
	}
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
		if query.Get("watch") == "1" {
			watchShell(request, socket, shells, session)
			return
		}
		// A shell already running answers whatever became of its project and its agent since; only a new one needs them.
		opening, err := newShellFor(workspace, askOf(request))
		if err != nil && !shells.Holds(session) {
			socket.Close(closeRefused, closeReason(err.Error()))
			return
		}
		// The shell outlives this request, so its writes cannot use the request's context.
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		watcher := &pane{socket: socket, ctx: ctx, holding: true}
		id, resumed, missed := shells.Attach(watcher, terminal.Request{
			Session:              session,
			Dir:                  opening.dir,
			Cols:                 wholeNumber(query.Get("cols")),
			Rows:                 wholeNumber(query.Get("rows")),
			TerminalAgentCommand: opening.terminalAgentCommand,
			TerminalAgentProgram: opening.card.TerminalAgent,
			Env:                  opening.env,
			Dark:                 query.Get("scheme") == "dark",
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
