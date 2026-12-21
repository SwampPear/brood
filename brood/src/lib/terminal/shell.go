package terminal

import (
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// One shell: what it has said, who is watching it, what it is doing, and what waits to be typed into it.
type Shell struct {
	Session string
	Agent   string // the terminal agent it opened as, or none
	pty     *pty

	lock       sync.Mutex
	project    string // the project's folder
	folder     string // where it was opened
	backlog    backlog
	watcher    *watcher
	watchers   uint64    // how many watchers it has had
	detachedAt time.Time // when its last watcher left, by the clock on the wall, which counts the hours a laptop is shut
	command    string    // waits to be typed once the prompt has settled
	nudge      *nudge    // waits to be typed into the agent once it is quiet and the person has stopped typing
	work       work
	ended      chan<- Departure // told once why the shell went, when whoever started it asked; nil otherwise
}

// Opens a shell nobody watches yet.
func openShell(session string, opening Opening, size Size) (*Shell, error) {
	pty, err := openPty(opening, size)
	if err != nil {
		return nil, err
	}

	return &Shell{Session: session, Agent: opening.Agent, pty: pty, project: opening.Project, folder: opening.Folder, command: opening.Command}, nil
}

// Makes the caller the shell's only watcher. Whoever watched it before is told it was taken. The backlog is read and the watcher put in place under one lock, so nothing is missed between them or said twice.
func (s *Shell) attach(resumed bool) *Attached {
	s.lock.Lock()
	defer s.lock.Unlock()

	// take the shell from whoever watches it
	s.dismiss(Departure{Reason: ReasonTaken})

	// watch it
	s.watchers++
	s.detachedAt = time.Time{}
	s.watcher = &watcher{id: s.watchers, output: make(chan string, readsAhead), gone: make(chan struct{})}

	return &Attached{Resumed: resumed, Missed: s.backlog.replay(), Watcher: s.watcher.id, watcher: s.watcher}
}

// Lets the shell's watcher go, if it has one, and tells it why. The shell's lock must be held.
func (s *Shell) dismiss(why Departure) {
	if s.watcher != nil {
		s.watcher.departed = why
		close(s.watcher.gone)
		s.watcher = nil
	}
}

// Lets a watcher go if it still watches, and starts the wait for somebody to come back for the shell.
func (s *Shell) detach(watcher uint64) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if s.watcher != nil && s.watcher.id == watcher {
		s.dismiss(Departure{Reason: reasonLeft})
		s.detachedAt = time.Now().Round(0)
	}
}

// Tells whoever is watching why the shell is going, and whoever started it the first time it is said: a shell that was ended also exits.
func (s *Shell) letGo(why Departure) {
	s.lock.Lock()
	defer s.lock.Unlock()

	s.dismiss(why)
	if s.ended != nil {
		s.ended <- why
		s.ended = nil
	}
}

// Types what the person did. What the terminal sends on its own, a reply to a query, a focus change or the mouse, is passed on but is not the person typing.
func (s *Shell) write(data string) {
	if !isTerminalReport(data) {
		s.lock.Lock()
		s.work.typed(time.Now())
		s.lock.Unlock()
	}
	s.pty.write(data)
}

// Returns the project the shell is in.
func (s *Shell) projectFolder() string {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.project
}

// Reports whether the shell was opened in the folder or under it.
func (s *Shell) wasOpenedIn(folder string) bool {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.folder == folder || strings.HasPrefix(s.folder, folder+string(filepath.Separator))
}

// Follows the shell's project to its new folder.
func (s *Shell) movedTo(project string) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if inside, err := filepath.Rel(s.project, s.folder); err == nil && filepath.IsLocal(inside) {
		s.folder = filepath.Join(project, inside)
	}
	s.project = project
}

// Reports whether the shell has been without a watcher for this long.
func (s *Shell) leftFor(span time.Duration) bool {
	s.lock.Lock()
	defer s.lock.Unlock()

	return !s.detachedAt.IsZero() && time.Since(s.detachedAt) >= span
}

// Returns what the shell is doing.
func (s *Shell) state() State {
	s.lock.Lock()
	defer s.lock.Unlock()

	return s.work.state
}

// Judges what the shell is doing, and reports whether that changed.
func (s *Shell) judge(now time.Time) bool {
	s.lock.Lock()
	defer s.lock.Unlock()

	before := s.work.state
	s.work.state = s.work.judge(now)

	return s.work.state != before
}

// Types what waits once the shell's output has settled: the line it opens with, then a nudge. Each is typed from a goroutine of its own, since a write waits on the program.
func (s *Shell) typeWhatWaits(now time.Time) {
	s.lock.Lock()
	defer s.lock.Unlock()

	if !s.work.quiet(now) {
		return
	}

	// the line it opens with
	if s.command != "" {
		command := s.command
		s.command = ""
		s.work.typedAt = now
		go s.pty.write(command + "\r")
		return
	}

	// a nudge
	if s.nudge != nil && !within(s.work.typedByPersonAt, now, typingPause) {
		waiting := *s.nudge
		s.nudge = nil
		go s.typeNudge(waiting)
	}
}

// Reads the shell until it ends, shows its watcher what it says, and returns the code it exited with.
func (s *Shell) readToEnd() int {
	buffer := make([]byte, 32*1024)
	var read []byte
	for {
		// read what it says next
		length, err := s.pty.terminal.Read(buffer)
		if length == 0 || err != nil {
			break
		}
		var said string
		said, read = takeCharacters(append(read, buffer[:length]...))
		if said == "" {
			continue
		}

		// keep it, and show the watcher
		s.lock.Lock()
		s.work.heard(said, time.Now())
		s.backlog.push(said)
		watcher := s.watcher
		s.lock.Unlock()
		if watcher != nil {
			watcher.show(said)
		}
	}

	return s.pty.exitCode()
}
