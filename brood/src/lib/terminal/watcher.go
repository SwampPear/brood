package terminal

// How many reads a page may fall behind by before the shell waits for it, so a flood of output is not held in memory.
const readsAhead = 64

// Why a watcher is let go.
type Reason int

const (
	ReasonTaken    Reason = iota // the shell went to another watcher
	ReasonEnded                  // the shell was ended on purpose
	ReasonExited                 // the shell exited
	ReasonStopping               // brood is stopping, and the next one will answer
	reasonLeft                   // the watcher left by itself
)

// Why a watcher was let go, and the code the shell exited with when that is why.
type Departure struct {
	Reason Reason
	Code   int
}

// Whoever is watching a shell. A shell has one watcher at most.
type watcher struct {
	id       uint64
	output   chan string   // what the shell says
	gone     chan struct{} // closed when the watcher is let go
	departed Departure     // why it was let go, set before gone closes
}

// A shell handed to a watcher: what it had said already, then everything it says until it lets the watcher go.
type Attached struct {
	Resumed bool   // false for a shell this watcher opened
	Missed  string // what it had said already
	Watcher uint64 // names the watcher, to detach it
	watcher *watcher
}

// Shows the watcher what the shell said, waiting for a page that is behind until the watcher is let go. The shell's lock must not be held.
func (w *watcher) show(said string) {
	select {
	case w.output <- said:
	case <-w.gone:
	}
}

// Returns what the shell said next, and false once the watcher is let go and has been shown all the shell said.
func (a *Attached) Next() (string, bool) {
	// what it said comes before its going
	select {
	case said := <-a.watcher.output:
		return said, true
	default:
	}

	// wait for either
	select {
	case said := <-a.watcher.output:
		return said, true
	case <-a.watcher.gone:
	}

	// say what was left as the watcher was let go
	select {
	case said := <-a.watcher.output:
		return said, true
	default:
		return "", false
	}
}

// Returns why the watcher was let go, and whether the shell let it go: a watcher that left by itself is told nothing. It is known once Next has returned false.
func (a *Attached) Departure() (Departure, bool) {
	<-a.watcher.gone

	return a.watcher.departed, a.watcher.departed.Reason != reasonLeft
}
