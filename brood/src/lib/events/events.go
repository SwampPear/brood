package events

import "sync"

// How many events a listener can be behind before it is told to read everything.
const queueSize = 64

// What an event says changed.
type Kind string

const (
	KindTree        Kind = "tree"        // a root's files changed
	KindAgents      Kind = "agents"      // an agent's file changed, or a run of one started, ended, or is stuck
	KindAutomations Kind = "automations" // an automation's file changed, or an agent's did and so whether one can run
	KindTerminals   Kind = "terminals"   // a shell opened, ended, or changed what it is doing
	KindInbox       Kind = "inbox"       // an agent asked the person something, or a question of theirs went
	KindResync      Kind = "resync"      // anything may have changed: read everything again
)

// What a page is told. It carries no paths: the page reads what changed whole.
type Event struct {
	Type Kind   `json:"type"`
	Root string `json:"root,omitempty"` // the root whose files changed, said by a tree event alone
}

// The one feed of events, which every page hears whoever publishes to it.
type Feed struct {
	lock      sync.Mutex
	listeners map[chan Event]bool
	closed    bool
}

// Returns a feed nobody listens to yet.
func NewFeed() *Feed {
	return &Feed{listeners: map[chan Event]bool{}}
}

// Tells every listener the event. One too far behind to take another is told to read everything instead, since the event it missed may be one nothing says again.
func (f *Feed) Publish(event Event) {
	f.lock.Lock()
	defer f.lock.Unlock()

	for listener := range f.listeners {
		select {
		case listener <- event:
		default:
			tellToReadEverything(listener)
		}
	}
}

// Returns the events published from now on, and what stops the listening. The events end when the listener stops or the feed closes.
func (f *Feed) Listen() (<-chan Event, func()) {
	f.lock.Lock()
	defer f.lock.Unlock()

	// start listening, to nothing when the feed has closed
	listener := make(chan Event, queueSize)
	if f.closed {
		close(listener)
	} else {
		f.listeners[listener] = true
	}

	return listener, func() { f.stop(listener) }
}

// Ends every listener's events, and those of any that comes later, so a page's connection does not hold brood open.
func (f *Feed) Close() {
	f.lock.Lock()
	defer f.lock.Unlock()

	for listener := range f.listeners {
		close(listener)
	}
	f.listeners = map[chan Event]bool{}
	f.closed = true
}

// Ends a listener's events, unless they have ended already.
func (f *Feed) stop(listener chan Event) {
	f.lock.Lock()
	defer f.lock.Unlock()

	if f.listeners[listener] {
		delete(f.listeners, listener)
		close(listener)
	}
}

// Empties a full listener's queue and leaves it one event, which says to read everything.
func tellToReadEverything(listener chan Event) {
	// drop what it has not read
	for range queueSize {
		select {
		case <-listener:
		default:
		}
	}

	// the feed's lock keeps every other sender out, so there is room
	listener <- Event{Type: KindResync}
}
