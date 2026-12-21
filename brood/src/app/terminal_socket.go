package app

import (
	"encoding/json"

	"github.com/SwampPear/brood/brood/src/lib/terminal"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/utils/httpserver"
)

// Why a terminal's socket closes. A code in the application range, 4000 and up, tells the page not to reconnect. Any other, as from a brood that is stopping, asks it to come back.
const (
	closeExited   = 1000 // the shell exited
	closeStopping = 1001 // brood is stopping
	closeTaken    = 4000 // another page took the shell
	closeEnded    = 4001 // the shell was ended on purpose
	closeRefused  = 4004 // there is no such shell, and none could be opened
)

// What a page sends a terminal: what was typed, or how large it now shows the shell.
type fromTerminalPage struct {
	Type string `json:"type"` // input or resize
	Data string `json:"data"`
	Cols uint16 `json:"cols"`
	Rows uint16 `json:"rows"`
}

// The first message on every terminal's socket.
type terminalReady struct {
	Type    string `json:"type"`    // ready
	Resumed bool   `json:"resumed"` // false for a new shell, the first or one standing in for a shell that is gone
}

// What a shell said.
type terminalOutput struct {
	Type string `json:"type"` // output
	Data string `json:"data"`
}

// The code a shell exited with.
type terminalExit struct {
	Type string `json:"type"` // exit
	Code int    `json:"code"`
}

// Attaches a page to the shell its session names, which is opened when there is none, shows it what the shell says and types what it sends, until either goes. The page leaving only detaches it.
func (a *App) AttachTerminal(user users.User, asked TerminalAsked, socket *httpserver.Socket) {
	// refuse a page that comes as brood stops
	if !a.pageArrives() {
		socket.Close(closeStopping, "")
		return
	}
	defer a.attached.Done()

	// find the shell, or open it
	attached, err := a.attachShell(user, asked)
	if err != nil {
		socket.Close(closeRefused, err.Error())
		return
	}
	defer a.shells.Detach(asked.Session, attached.Watcher)

	// show and type apart, since a program that is not reading what is typed may be waiting for what it says to be shown
	shown := make(chan struct{})
	go func() {
		defer close(shown)
		showShell(socket, attached)
	}()
	typed := make(chan struct{})
	go func() {
		defer close(typed)
		a.typeIntoShell(socket, asked.Session)
	}()

	// wait for the shell to let the page go, or the page to leave, which lets the showing end
	select {
	case <-shown:
	case <-typed:
		a.shells.Detach(asked.Session, attached.Watcher)
		<-shown
	}
}

// Shows the page what the shell had said and then all it says, and closes the socket with why that ended.
func showShell(socket *httpserver.Socket, attached *terminal.Attached) {
	// what it had said
	if socket.Send(terminalReady{Type: "ready", Resumed: attached.Resumed}) != nil {
		return
	}
	if socket.Send(terminalOutput{Type: "output", Data: attached.Missed}) != nil {
		return
	}

	// all it says
	for said, more := attached.Next(); more; said, more = attached.Next() {
		if socket.Send(terminalOutput{Type: "output", Data: said}) != nil {
			return
		}
	}

	// why it ended, unless the page left
	departure, letGo := attached.Departure()
	if !letGo {
		return
	}
	switch departure.Reason {
	case terminal.ReasonTaken:
		socket.Close(closeTaken, "")
	case terminal.ReasonEnded:
		socket.Close(closeEnded, "")
	case terminal.ReasonStopping:
		socket.Close(closeStopping, "")
	case terminal.ReasonExited:
		_ = socket.Send(terminalExit{Type: "exit", Code: departure.Code})
		socket.Close(closeExited, "")
	}
}

// Types what the page sends into the shell and resizes it as the page says, until the page leaves. A message that is neither is passed over.
func (a *App) typeIntoShell(socket *httpserver.Socket, session string) {
	for {
		sent, err := socket.Read()
		if err != nil {
			return
		}
		var message fromTerminalPage
		if json.Unmarshal([]byte(sent), &message) != nil {
			continue
		}
		switch message.Type {
		case "input":
			a.shells.Write(session, message.Data)
		case "resize":
			a.shells.Resize(session, terminal.Size{Cols: message.Cols, Rows: message.Rows})
		}
	}
}

// Counts a page that attaches to a shell, so brood waits for it to be told why as it stops, and reports whether brood is still running.
func (a *App) pageArrives() bool {
	a.lock.Lock()
	defer a.lock.Unlock()

	if !a.closing {
		a.attached.Add(1)
	}

	return !a.closing
}
