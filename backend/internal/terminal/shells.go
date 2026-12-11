// Package terminal runs login shells in ptys that outlive the sockets watching them: a shell ends when it exits, when its tab is closed, or when nobody has come back for it in a day.
package terminal

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/creack/pty"
)

const term = "xterm-256color"

// What TUIs that read COLORFGBG take the ground to be; one inherited from the terminal the server was started in would describe that terminal instead.
const (
	lightGround = "0;15"
	darkGround  = "15;0"
)

const (
	defaultCols = 80
	defaultRows = 24
)

// Long enough to survive a laptop shut overnight: the timer does not tick while asleep, but the clock it is measured against does.
const detachedFor = 24 * time.Hour

const reapEvery = time.Minute

// How long a new shell's output must stop before its prompt is taken to be up: startup files print in bursts, and a line typed between them can be taken by whatever runs next.
const promptSettles = 250 * time.Millisecond

const scrollback = 256 * 1024

// endedKept is how many ended shells' words are kept, each at most a scrollback.
const endedKept = 32

// A nudge waits this long after the person's last keystroke, so it does not land in the middle of what they are typing.
const typingPause = 5 * time.Second

// The return goes this long after a nudge's text: sent together, a TUI can take the two as one paste and keep the return as a newline.
const enterAfter = 100 * time.Millisecond

// A shell is working while it keeps writing: every agent animates a spinner as it works and writes nothing once idle, and one stray redraw is not work.
const (
	workingWithin    = 2 * time.Second
	workingWrites    = 4
	echoAfterInput   = 300 * time.Millisecond
	judgeStatesEvery = 250 * time.Millisecond
)

// State is what a shell is doing: working, idle, or waiting on the person since it rang for them. Gone is said once, when a shell has ended.
type State string

const (
	Idle    State = "idle"
	Working State = "working"
	Waiting State = "waiting"
	Gone    State = "gone"
)

// A server started from inside a Claude Code session hands these down, and a claude run in the shell would then think it is a nested child.
var inheritedSession = []string{
	"CLAUDECODE",
	"CLAUDE_CODE_CHILD_SESSION",
	"CLAUDE_CODE_ENTRYPOINT",
	"CLAUDE_CODE_EXECPATH",
	"CLAUDE_CODE_SESSION_ID",
	"CLAUDE_EFFORT",
	"CLAUDE_PID",
}

func Ambient() []string {
	return slices.DeleteFunc(os.Environ(), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(inheritedSession, name)
	})
}

func shellPath() string {
	if login := os.Getenv("SHELL"); login != "" {
		return login
	}
	return "/bin/bash"
}

// Cols and Rows are the size of the terminal that will show the shell: it draws its first prompt before a resize can arrive.
// TerminalAgentCommand, when given, is typed into a new shell once it has drawn its prompt, so the shell is still there when the agent exits and ^C and ^Z reach the agent as they would any program.
type Request struct {
	Session              string
	Dir                  string
	Cols                 int
	Rows                 int
	TerminalAgentCommand string
	// TerminalAgentProgram is the agent's own program, such as claude, which must hold the terminal for a nudge to go. It is not read from the command, since a line the profile wrote can start with a launcher, a runtime or a shell.
	TerminalAgentProgram string
	Dark                 bool
	// Env is added to the shell's own environment, over anything it inherits under the same name.
	Env map[string]string
}

// Why a watcher is let go: the shell went to another watcher, the shell was ended on purpose, or the server is stopping and a new one will answer.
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

type shell struct {
	id  string
	pty *os.File
	cmd *exec.Cmd
	// startErr is why the shell could not start, which a tab is shown and Start answers.
	startErr error

	mutex      sync.Mutex
	backlog    []byte
	watcher    Watcher
	detachedAt time.Time
	// started is a shell brood started for its own work, which is the only kind watched, and whose words are kept once it ends.
	started bool
	// The agent's command until it is typed, then any nudge waiting, and the wait for the shell's output to settle before typing either.
	terminalAgentCommand string
	nudge                string
	nudgeWanted          func() bool
	settling             *time.Timer
	// terminalAgentProgram is the agent's own program; a nudge goes only while a process running it holds the terminal.
	terminalAgentProgram string
	// lastInput is when the person last typed, which a nudge waits on; typedAt also counts what brood types.
	lastInput time.Time

	state     State
	writes    []time.Time
	typedAt   time.Time
	attention attention
	// Rung for the person, who has not typed since.
	called bool
	// Startup files print in bursts that are not work, so writes count only once the shell's output has first gone quiet.
	settled     bool
	lastWriteAt time.Time
}

type Shells struct {
	now func() time.Time

	mutex        sync.Mutex
	held         map[string]*shell
	reaper       chan struct{}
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

func NewShells() *Shells {
	shells := &Shells{now: time.Now, held: map[string]*shell{}, reaper: make(chan struct{})}
	go shells.tending()
	return shells
}

func (shells *Shells) tending() {
	reaping := time.NewTicker(reapEvery)
	defer reaping.Stop()
	judging := time.NewTicker(judgeStatesEvery)
	defer judging.Stop()
	for {
		select {
		case <-shells.reaper:
			return
		case <-reaping.C:
			shells.ReapNow(detachedFor)
		case <-judging.C:
			shells.judgeStates()
		}
	}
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
		states[id] = one.state
		one.mutex.Unlock()
	}
	return states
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

// judge is called with the shell's mutex held.
func (one *shell) judge(now time.Time) State {
	one.writes = slices.DeleteFunc(one.writes, func(at time.Time) bool { return now.Sub(at) > workingWithin })
	if !one.settled && now.Sub(one.lastWriteAt) >= promptSettles {
		one.settled = true
	}
	switch {
	case one.called:
		return Waiting
	case len(one.writes) >= workingWrites:
		return Working
	default:
		return Idle
	}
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

	one.mutex.Lock()
	previous := one.watcher
	one.watcher = watcher
	one.detachedAt = time.Time{}
	missed = string(one.backlog)
	one.mutex.Unlock()
	if previous != nil && previous != watcher {
		previous.Close(Taken)
	}
	return one.id, found != nil, missed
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
	if !isTerminalReport(data) {
		one.mutex.Lock()
		one.typedAt = shells.now()
		one.lastInput = one.typedAt
		one.called = false
		one.mutex.Unlock()
	}
	one.pty.WriteString(data)
}

// Nudge types a line into a shell, then a return, once its output has settled and the person has stopped typing, only while the agent brood started holds the terminal, and only if stillWanted says so as it goes; a newer line replaces one still waiting.
func (shells *Shells) Nudge(id, line string, stillWanted func() bool) {
	one := shells.shell(id)
	if one == nil {
		return
	}
	one.mutex.Lock()
	defer one.mutex.Unlock()
	one.nudge, one.nudgeWanted = line, stillWanted
	one.settleThenType(shells.now)
}

// agentInFront is whether the agent's program holds the terminal: not the shell, and not some other program the person ran after the agent exited. The terminal's foreground process group is asked, then whether any process in it runs the agent's program, which a launcher may run as its first argument, as node does, or hand to a binary of its own named for it, as muse does with muse-bin-<version>.
func (one *shell) terminalAgentInFront() bool {
	front := one.foreground()
	if front == 0 || one.terminalAgentProgram == "" {
		return false
	}
	listed, err := exec.Command("ps", "-axo", "pgid=,args=").Output()
	if err != nil {
		return false
	}
	for line := range strings.SplitSeq(string(listed), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != strconv.Itoa(front) {
			continue
		}
		for _, word := range fields[1:min(len(fields), 3)] {
			if name := filepath.Base(word); name == one.terminalAgentProgram || strings.HasPrefix(name, one.terminalAgentProgram+"-") {
				return true
			}
		}
	}
	return false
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
	one.mutex.Lock()
	defer one.mutex.Unlock()
	if one.watcher != watcher {
		return
	}
	one.watcher = nil
	one.detachedAt = shells.now()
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
	one.mutex.Lock()
	previous := one.watcher
	one.watcher = watcher
	missed = string(one.backlog)
	one.mutex.Unlock()
	if previous != nil && previous != watcher {
		previous.Close(Taken)
	}
	return missed, true
}

// Unwatch lets go of a shell that was only watched, which is not then waited on to be come back for, as one a page held is.
func (shells *Shells) Unwatch(id string, watcher Watcher) {
	one := shells.shell(id)
	if one == nil {
		return
	}
	one.mutex.Lock()
	defer one.mutex.Unlock()
	if one.watcher == watcher {
		one.watcher = nil
	}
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
	case <-shells.reaper:
	default:
		close(shells.reaper)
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

func (shells *Shells) shell(id string) *shell {
	shells.mutex.Lock()
	defer shells.mutex.Unlock()
	return shells.held[id]
}

func (shells *Shells) spawn(request Request, id string) *shell {
	command := exec.Command(shellPath(), "-l")
	command.Dir = request.Dir
	ground := lightGround
	if request.Dark {
		ground = darkGround
	}
	command.Env = append(Ambient(), "TERM="+term, "COLORFGBG="+ground)
	for name, value := range request.Env {
		command.Env = append(command.Env, name+"="+value)
	}
	cols, rows := request.Cols, request.Rows
	if cols <= 0 {
		cols = defaultCols
	}
	if rows <= 0 {
		rows = defaultRows
	}
	one := &shell{id: id, cmd: command, terminalAgentCommand: request.TerminalAgentCommand, terminalAgentProgram: request.TerminalAgentProgram, state: Idle, lastWriteAt: shells.now()}
	file, err := pty.StartWithSize(command, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	if err != nil {
		// Filed anyway so the tab asking is answered; the message says why, and it reaps like any other.
		one.pty, _ = os.Open(os.DevNull)
		one.backlog = []byte("brood could not start a shell: " + err.Error() + "\r\n")
		one.startErr = err
		shells.held[id] = one
		return one
	}
	one.pty = file
	shells.held[id] = one
	go shells.pump(one)
	return one
}

// settleThenType restarts the wait on every output, so what waits is typed once, after the last burst: the agent's command first, and a nudge only once the agent is running. Either one's echo is typing, not work. Called with the shell's mutex held.
func (one *shell) settleThenType(now func() time.Time) {
	if one.settling != nil {
		one.settling.Reset(promptSettles)
		return
	}
	one.settling = time.AfterFunc(promptSettles, func() {
		one.mutex.Lock()
		if one.terminalAgentCommand != "" {
			command := one.terminalAgentCommand
			one.terminalAgentCommand = ""
			one.typedAt = now()
			one.mutex.Unlock()
			one.pty.WriteString(command + "\r")
			return
		}
		if typing := one.lastInput.Add(typingPause).Sub(now()); one.nudge != "" && typing > 0 {
			one.settling.Reset(typing)
			one.mutex.Unlock()
			return
		}
		line, wanted := one.nudge, one.nudgeWanted
		one.nudge, one.nudgeWanted = "", nil
		one.mutex.Unlock()
		// An agent that has exited leaves the shell's prompt, or whatever the person ran next, holding the terminal, where the line would run as a command.
		if line != "" && one.terminalAgentInFront() && (wanted == nil || wanted()) {
			// A nudge sets the agent to work as a person's typing does, so it ends a wait on the person as typing does.
			one.mutex.Lock()
			one.typedAt = now()
			one.called = false
			one.mutex.Unlock()
			one.pty.WriteString(line)
			time.AfterFunc(enterAfter, func() { one.pty.WriteString("\r") })
		}
	})
}

func (shells *Shells) pump(one *shell) {
	buffer := make([]byte, 32*1024)
	// A pty read ends wherever the kernel had bytes, often mid-character; sent as it stands, each half becomes replacement glyphs in the JSON frame.
	var partial []byte
	for {
		read, err := one.pty.Read(buffer)
		if read > 0 {
			said := append(partial, buffer[:read]...)
			whole, rest := characters(said)
			partial = slices.Clone(rest)
			if len(whole) > 0 {
				one.mutex.Lock()
				one.backlog = tail(append(one.backlog, whole...))
				one.heard(whole, shells.now())
				watcher := one.watcher
				if one.terminalAgentCommand != "" || one.nudge != "" {
					one.settleThenType(shells.now)
				}
				one.mutex.Unlock()
				if watcher != nil {
					watcher.Output(string(whole))
				}
			}
		}
		if err != nil {
			break
		}
	}
	code := 0
	if err := one.cmd.Wait(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else {
			code = 1
		}
	}
	shells.mutex.Lock()
	exited := shells.exited
	shells.mutex.Unlock()
	for _, listener := range exited {
		listener(one.id, code)
	}
	shells.forget(one)

	one.mutex.Lock()
	watcher := one.watcher
	one.watcher = nil
	one.mutex.Unlock()
	if watcher != nil {
		watcher.Exit(code)
		watcher.Close(Exited)
	}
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
	one.terminalAgentCommand = ""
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

// heard counts a write as work unless it echoes what was just typed, and a ring for the person makes the shell wait on them, unless it answers a key, as a shell rings on a completion that found nothing. Called with the shell's mutex held.
func (one *shell) heard(data []byte, at time.Time) {
	one.lastWriteAt = at
	answersTyping := at.Sub(one.typedAt) <= echoAfterInput
	if one.settled && !answersTyping {
		one.writes = append(one.writes, at)
	}
	if one.attention.scan(data) && !answersTyping {
		one.called = true
	}
}

// tail cuts the backlog on a line where it can, so what a returning pane replays does not open mid-line.
func tail(backlog []byte) []byte {
	if len(backlog) <= scrollback {
		return backlog
	}
	cut := len(backlog) - scrollback
	line := indexFrom(backlog, cut, '\n')
	if line == -1 || line-cut > 4096 {
		return backlog[boundary(backlog, cut):]
	}
	return backlog[line+1:]
}

// characters splits off a trailing incomplete character. A trailing byte that can begin nothing valid counts as whole, so it cannot stall everything behind it.
func characters(data []byte) (whole, partial []byte) {
	for at := len(data) - 1; at >= 0 && len(data)-at < utf8.UTFMax; at-- {
		if !utf8.RuneStart(data[at]) {
			continue
		}
		if utf8.FullRune(data[at:]) {
			break
		}
		return data[:at], data[at:]
	}
	return data, nil
}

func boundary(backlog []byte, cut int) int {
	for at := cut; at < len(backlog) && at-cut < utf8.UTFMax; at++ {
		if utf8.RuneStart(backlog[at]) {
			return at
		}
	}
	return cut
}

func indexFrom(backlog []byte, from int, want byte) int {
	if at := slices.Index(backlog[from:], want); at >= 0 {
		return from + at
	}
	return -1
}

func newName() string {
	held := make([]byte, 16)
	rand.Read(held)
	return hex.EncodeToString(held)
}
