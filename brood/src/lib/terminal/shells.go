package terminal

import (
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/events"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// How long a shell is kept with nobody watching: long enough to survive a laptop shut overnight.
const detachedFor = 24 * time.Hour

// How often the shells are tended.
const tendEvery = 100 * time.Millisecond

// A running shell, as a page is told of it.
type Listed struct {
	Session string  `json:"session"`
	Project string  `json:"project"` // the project's folder
	Agent   *string `json:"agent"`   // the terminal agent it opened as, or none
	State   State   `json:"state"`
}

// The shells brood is running, which outlive the pages watching them: a shell ends when it exits, when it, its project or its worktree is ended, when brood stops, or when nobody has come back for it in a day.
type Shells struct {
	events  *events.Feed
	lock    sync.Mutex
	held    map[string]*Shell // by session
	stopped chan struct{}     // closed when brood stops
}

// Returns the shells, none yet, which tell the events when one opens, ends or changes what it is doing.
func NewShells(feed *events.Feed) *Shells {
	shells := &Shells{events: feed, held: map[string]*Shell{}, stopped: make(chan struct{})}
	go shells.tend()

	return shells
}

// Judges what each shell is doing, types what waits for its prompt, and ends the ones left alone too long, until brood stops.
func (s *Shells) tend() {
	tick := time.NewTicker(tendEvery)
	defer tick.Stop()

	for {
		select {
		case <-s.stopped:
			return
		case now := <-tick.C:
			changed := false
			for _, shell := range s.all() {
				changed = shell.judge(now) || changed
				shell.typeWhatWaits(now)
			}
			if changed {
				s.tellPages()
			}
			s.endAll(func(shell *Shell) bool { return shell.leftFor(detachedFor) }, Departure{Reason: ReasonEnded})
		}
	}
}

// Tells every page the shells changed.
func (s *Shells) tellPages() {
	s.events.Publish(events.Event{Type: events.KindTerminals})
}

// Returns every shell.
func (s *Shells) all() []*Shell {
	s.lock.Lock()
	defer s.lock.Unlock()

	shells := []*Shell{}
	for _, shell := range s.held {
		shells = append(shells, shell)
	}

	return shells
}

// Returns the shell the session names, or none.
func (s *Shells) shellOf(session string) *Shell {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.held[session]
}

// Reports whether the session names a running shell.
func (s *Shells) Holds(session string) bool {
	return s.shellOf(session) != nil
}

// Returns the folder of the project a session's shell is in, and whether the shell is running.
func (s *Shells) ProjectOf(session string) (string, bool) {
	shell := s.shellOf(session)
	if shell == nil {
		return "", false
	}

	return shell.projectFolder(), true
}

// Hands the caller the shell the session names, or opens a new one when there is none. The opening may be left out only for a shell that is running.
func (s *Shells) Attach(session string, size Size, opening *Opening) (*Attached, error) {
	s.lock.Lock()
	defer s.lock.Unlock()

	// hand over a shell that is running
	if shell, running := s.held[session]; running {
		return shell.attach(true), nil
	}
	if opening == nil {
		return nil, failure.NotFound("this shell has ended")
	}

	// open a new one
	shell, err := openShell(session, *opening, size)
	if err != nil {
		return nil, err
	}
	s.held[session] = shell
	attached := shell.attach(false)
	go s.follow(shell)
	s.tellPages()

	return attached, nil
}

// Reads a shell until it exits, then forgets it and tells its watcher the code.
func (s *Shells) follow(shell *Shell) {
	code := shell.readToEnd()
	s.forget(shell)
	shell.letGo(Departure{Reason: ReasonExited, Code: code})
}

// Lets a watcher go, so its shell waits for somebody to come back.
func (s *Shells) Detach(session string, watcher uint64) {
	if shell := s.shellOf(session); shell != nil {
		shell.detach(watcher)
	}
}

// Types into a shell, and waits for as long as its program does not read.
func (s *Shells) Write(session, data string) {
	if shell := s.shellOf(session); shell != nil {
		shell.write(data)
	}
}

// Tells a shell how large its terminal is now.
func (s *Shells) Resize(session string, size Size) {
	if shell := s.shellOf(session); shell != nil {
		shell.pty.resize(size)
	}
}

// Returns the running shells, in the order of their sessions.
func (s *Shells) List() []Listed {
	listed := []Listed{}
	for _, shell := range s.all() {
		one := Listed{Session: shell.Session, Project: shell.projectFolder(), State: shell.state()}
		if shell.Agent != "" {
			one.Agent = &shell.Agent
		}
		listed = append(listed, one)
	}
	slices.SortFunc(listed, func(a, b Listed) int { return strings.Compare(a.Session, b.Session) })

	return listed
}
