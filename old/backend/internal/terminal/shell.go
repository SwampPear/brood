package terminal

import (
	"errors"
	"os"
	"os/exec"
	"slices"
	"sync"
	"time"

	"github.com/SwampPear/brood/backend/internal/utils/ansi"
)

// How long a new shell's output must stop before its prompt is taken to be up: startup files print in bursts, and a line typed between them can be taken by whatever runs next.
const promptSettles = 250 * time.Millisecond

// A shell is working while it keeps writing: every agent animates a spinner as it works and writes nothing once idle, and one stray redraw is not work.
const (
	workingWithin  = 2 * time.Second
	workingWrites  = 4
	echoAfterInput = 300 * time.Millisecond
)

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
	// The line to type once settled until it is typed, then any nudge waiting, and the wait for the shell's output to settle before typing either.
	typeOnceSettled string
	nudge           string
	nudgeWanted     func() bool
	settling        *time.Timer
	// nudgeOnlyUnder is the program a nudge goes to; a nudge goes only while a process running it holds the terminal.
	nudgeOnlyUnder string
	// lastInput is when the person last typed, which a nudge waits on; typedAt also counts what brood types.
	lastInput time.Time

	// state is empty until first judged, so the judge says even a shell that never leaves idle.
	state     State
	writes    []time.Time
	typedAt   time.Time
	attention ansi.Attention
	// Rung for the person, who has not typed since.
	called bool
	// Startup files print in bursts that are not work, so writes count only once the shell's output has first gone quiet.
	settled     bool
	lastWriteAt time.Time
}

// handTo makes watcher the shell's only watcher and answers what the shell has said so far; whoever watched it before is told it was taken. cameBack ends the wait for somebody to come back for it.
func (one *shell) handTo(watcher Watcher, cameBack bool) (missed string) {
	one.mutex.Lock()
	previous := one.watcher
	one.watcher = watcher
	if cameBack {
		one.detachedAt = time.Time{}
	}
	missed = string(one.backlog)
	one.mutex.Unlock()
	if previous != nil && previous != watcher {
		previous.Close(Taken)
	}
	return missed
}

// letGo drops watcher if it still watches, and starts the wait for somebody to come back for the shell at leftAt unless it is zero.
func (one *shell) letGo(watcher Watcher, leftAt time.Time) {
	one.mutex.Lock()
	defer one.mutex.Unlock()
	if one.watcher != watcher {
		return
	}
	one.watcher = nil
	if !leftAt.IsZero() {
		one.detachedAt = leftAt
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

// heard counts a write as work unless it echoes what was just typed, and a ring for the person makes the shell wait on them, unless it answers a key, as a shell rings on a completion that found nothing. Called with the shell's mutex held.
func (one *shell) heard(data []byte, at time.Time) {
	one.lastWriteAt = at
	answersTyping := at.Sub(one.typedAt) <= echoAfterInput
	if one.settled && !answersTyping {
		one.writes = append(one.writes, at)
	}
	if one.attention.Scan(data) && !answersTyping {
		one.called = true
	}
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
				if one.typeOnceSettled != "" || one.nudge != "" {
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
