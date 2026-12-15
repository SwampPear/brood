// Package terminal runs login shells in ptys that outlive the sockets watching them: a shell ends when it exits, when its tab is closed, or when nobody has come back for it in a day.
package terminal

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/SwampPear/brood/backend/internal/utils/ansi"
	"github.com/SwampPear/brood/backend/internal/utils/process"
	"github.com/creack/pty"
)

// Long enough to survive a laptop shut overnight: the timer does not tick while asleep, but the clock it is measured against does.
const detachedFor = 24 * time.Hour

const reapEvery = time.Minute

const judgeStatesEvery = 250 * time.Millisecond

// endedKept is how many ended shells' words are kept, each at most a scrollback.
const endedKept = 32

// State is what a shell is doing: working, idle, or waiting on the person since it rang for them. Gone is said once, when a shell has ended.
type State string

const (
	Idle    State = "idle"
	Working State = "working"
	Waiting State = "waiting"
	Gone    State = "gone"
)

// Why a watcher is let go: the shell went to another watcher, was ended on purpose, or exited, or the server is stopping and a new one will answer.
type Departure int

const (
	Taken Departure = iota
	Ended
	Stopping
	Exited
)

type Watcher interface {
	Output(data string)
	Exit(code int)
	Close(why Departure)
}

type Shells struct {
	now func() time.Time

	mutex        sync.Mutex
	held         map[string]*shell
	stopTending  chan struct{}
	stateChanged []func(session string, state State)
	exited       []func(session string, code int)
	// What the last shells brood started had said when they ended, oldest first, for whoever comes to watch one too late.
	ended []endedShell
	// Held while a change is worked out and told, so a shell's last state is never told after its end.
	telling sync.Mutex
}

type endedShell struct {
	id   string
	said string
}

func (shells *Shells) tending() {
	reaping := time.NewTicker(reapEvery)
	defer reaping.Stop()
	judging := time.NewTicker(judgeStatesEvery)
	defer judging.Stop()
	for {
		select {
		case <-shells.stopTending:
			return
		case <-reaping.C:
			shells.ReapNow(detachedFor)
		case <-judging.C:
			shells.judgeStates()
		}
	}
}

func (shells *Shells) judgeStates() {
	shells.telling.Lock()
	defer shells.telling.Unlock()
	now := shells.now()
	shells.mutex.Lock()
	listeners := shells.stateChanged
	changed := map[string]State{}
	for id, one := range shells.held {
		one.mutex.Lock()
		if state := one.judge(now); state != one.state {
			one.state = state
			changed[id] = state
		}
		one.mutex.Unlock()
	}
	shells.mutex.Unlock()
	for id, state := range changed {
		for _, listener := range listeners {
			listener(id, state)
		}
	}
}

func (shells *Shells) shell(id string) *shell {
	shells.mutex.Lock()
	defer shells.mutex.Unlock()
	return shells.held[id]
}

// forget takes a shell off the list and says it ended, unless another shell has taken its name since.
func (shells *Shells) forget(one *shell) bool {
	shells.telling.Lock()
	defer shells.telling.Unlock()
	shells.mutex.Lock()
	if shells.held[one.id] != one {
		shells.mutex.Unlock()
		return false
	}
	delete(shells.held, one.id)
	if one.started {
		one.mutex.Lock()
		shells.ended = append(shells.ended, endedShell{id: one.id, said: string(one.backlog)})
		one.mutex.Unlock()
		shells.ended = shells.ended[max(0, len(shells.ended)-endedKept):]
	}
	listeners := shells.stateChanged
	shells.mutex.Unlock()
	for _, listener := range listeners {
		listener(one.id, Gone)
	}
	return true
}

func (shells *Shells) kill(id string, why Departure) bool {
	one := shells.shell(id)
	if one == nil || !shells.forget(one) {
		return false
	}
	// The watcher is let go before the pty closes, so a killed shell is not reported as an exit to a pane that may be remounting under the same name.
	one.mutex.Lock()
	watcher := one.watcher
	one.watcher = nil
	one.typeOnceSettled = ""
	one.nudge, one.nudgeWanted = "", nil
	one.mutex.Unlock()

	if one.cmd.Process != nil {
		one.cmd.Process.Kill()
	}
	one.pty.Close()
	if watcher != nil {
		watcher.Close(why)
	}
	return true
}

func newName() string {
	held := make([]byte, 16)
	rand.Read(held)
	return hex.EncodeToString(held)
}

func NewShells() *Shells {
	shells := &Shells{now: time.Now, held: map[string]*shell{}, stopTending: make(chan struct{})}
	go shells.tending()
	return shells
}

// OnStateChange adds a listener told each time a shell's state changes.
func (shells *Shells) OnStateChange(listener func(session string, state State)) {
	shells.mutex.Lock()
	defer shells.mutex.Unlock()
	shells.stateChanged = append(shells.stateChanged, listener)
}

// OnExit adds a listener told the code each shell exits with, before the shell is said to be gone. A shell killed is said to be gone first.
func (shells *Shells) OnExit(listener func(session string, code int)) {
	shells.mutex.Lock()
	defer shells.mutex.Unlock()
	shells.exited = append(shells.exited, listener)
}

func (shells *Shells) States() map[string]State {
	shells.mutex.Lock()
	defer shells.mutex.Unlock()
	states := make(map[string]State, len(shells.held))
	for id, one := range shells.held {
		one.mutex.Lock()
		states[id] = cmp.Or(one.state, Idle)
		one.mutex.Unlock()
	}
	return states
}

func (shells *Shells) Count() int {
	shells.mutex.Lock()
	defer shells.mutex.Unlock()
	return len(shells.held)
}

// Attach hands a watcher the shell it names, or a new one when that shell is gone, and what it has said so far: a new shell may have printed before the watcher arrived, and one that failed to start says why.
func (shells *Shells) Attach(watcher Watcher, request Request) (id string, resumed bool, missed string) {
	shells.mutex.Lock()
	found := shells.held[request.Session]
	one := found
	if one == nil {
		name := request.Session
		if name == "" {
			name = newName()
		}
		one = shells.spawn(request, name)
	}
	shells.mutex.Unlock()
	return one.id, found != nil, one.handTo(watcher, true)
}

// Start opens a shell no page watches, for brood's own work, under the session the request names, and answers why when it cannot start, keeping nothing. Nobody having come back for it, it is not reaped: whoever starts it ends it.
func (shells *Shells) Start(request Request) error {
	shells.mutex.Lock()
	defer shells.mutex.Unlock()
	one := shells.spawn(request, request.Session)
	if one.startErr != nil {
		delete(shells.held, request.Session)
		one.pty.Close()
		return one.startErr
	}
	one.started = true
	return nil
}

// Write types into a shell, which answers whoever it was waiting on. What the terminal sends on its own, a reply to a query, a focus change or the mouse, is not the person typing.
func (shells *Shells) Write(id, data string) {
	one := shells.shell(id)
	if one == nil {
		return
	}
	if !ansi.IsTerminalReport(data) {
		one.mutex.Lock()
		one.typedAt = shells.now()
		one.lastInput = one.typedAt
		one.called = false
		one.mutex.Unlock()
	}
	one.pty.WriteString(data)
}

// Resize ignores a zero dimension, which a pty rejects and a hidden terminal reports.
func (shells *Shells) Resize(id string, cols, rows int) {
	one := shells.shell(id)
	if one == nil || cols <= 0 || rows <= 0 {
		return
	}
	pty.Setsize(one.pty, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
}

func (shells *Shells) Detach(id string, watcher Watcher) {
	one := shells.shell(id)
	if one == nil {
		return
	}
	one.letGo(watcher, shells.now())
}

// Watch hands a watcher a running shell brood started and what it has said so far, and answers false when there is none: no shell is made to be watched, and one a page opened is its page's alone. Whoever held it before is told it was taken.
func (shells *Shells) Watch(watcher Watcher, id string) (missed string, found bool) {
	shells.mutex.Lock()
	one := shells.held[id]
	if one != nil && !one.started {
		one = nil
	}
	shells.mutex.Unlock()
	if one == nil {
		return "", false
	}
	return one.handTo(watcher, false), true
}

// Unwatch lets go of a shell that was only watched, which is not then waited on to be come back for, as one a page held is.
func (shells *Shells) Unwatch(id string, watcher Watcher) {
	one := shells.shell(id)
	if one == nil {
		return
	}
	one.letGo(watcher, time.Time{})
}

// Said is what a shell brood started had said when it ended, for as long as it is kept: the last few are, until the server stops.
func (shells *Shells) Said(id string) (said string, kept bool) {
	shells.mutex.Lock()
	defer shells.mutex.Unlock()
	for _, one := range shells.ended {
		if one.id == id {
			return one.said, true
		}
	}
	return "", false
}

// Finish ends a shell somebody is done with, and answers whether there was one: it may have exited a moment before.
func (shells *Shells) Finish(id string) bool {
	return shells.kill(id, Ended)
}

func (shells *Shells) ReapNow(within time.Duration) {
	deadline := shells.now().Add(-within)
	shells.mutex.Lock()
	going := []string{}
	for id, one := range shells.held {
		one.mutex.Lock()
		if !one.detachedAt.IsZero() && !one.detachedAt.After(deadline) {
			going = append(going, id)
		}
		one.mutex.Unlock()
	}
	shells.mutex.Unlock()
	for _, id := range going {
		shells.kill(id, Ended)
	}
}

func (shells *Shells) Close() {
	select {
	case <-shells.stopTending:
	default:
		close(shells.stopTending)
	}
	shells.mutex.Lock()
	going := make([]string, 0, len(shells.held))
	for id := range shells.held {
		going = append(going, id)
	}
	shells.mutex.Unlock()
	for _, id := range going {
		shells.kill(id, Stopping)
	}
}

func (shells *Shells) Holds(id string) bool { return shells.shell(id) != nil }

// WorkingFolders is the folder every process under a shell is working in: the shell's own and that of anything started from it, an agent included, wherever it has gone since. Job control gives a foreground program a process group of its own, so processes are found by descent rather than by group. Not being able to look is an error, never an empty answer, since an empty one lets a worktree be taken from under a terminal.
func (shells *Shells) WorkingFolders() ([]string, error) {
	shells.mutex.Lock()
	roots := []int{}
	for _, one := range shells.held {
		if one.cmd.Process != nil {
			roots = append(roots, one.cmd.Process.Pid)
		}
	}
	shells.mutex.Unlock()
	if len(roots) == 0 {
		return nil, nil
	}
	all, err := process.List()
	if err != nil {
		return nil, err
	}
	return process.WorkingFolders(process.Descendants(roots, all))
}
