package terminal

import (
	"slices"
	"time"
)

// How long a new shell's output must stop before its prompt is taken to be up: startup files print in bursts, and a line typed between them can be taken by whatever runs next.
const promptSettles = 250 * time.Millisecond

// A shell is working while it keeps writing: every agent animates a spinner as it works and writes nothing once idle, and one stray redraw is not work.
const (
	workingWithin = 2 * time.Second
	workingWrites = 4
)

// A write this soon after a key answers the key.
const echoAfterInput = 300 * time.Millisecond

// What a shell is doing.
type State string

const (
	StateIdle    State = "idle"
	StateWorking State = "working"
	StateWaiting State = "waiting" // on the person, since it rang for them
)

// What tells what a shell is doing: when it wrote, when it was typed into, and whether it rang.
type work struct {
	typedAt         time.Time   // when anything was last typed, by the person or by brood
	typedByPersonAt time.Time   // when the person last typed
	lastWriteAt     time.Time   // when the shell last said anything
	settled         bool        // startup files print in bursts that are not work, so writes count only once the output has first gone quiet
	writes          []time.Time // the writes that count as work, the recent ones
	attention       attention
	called          bool // rung for the person, who has not typed since
	state           State
}

// Returns what the shell is doing now.
func (w *work) judge(now time.Time) State {
	// forget old writes, and see whether the startup has gone quiet
	w.writes = slices.DeleteFunc(w.writes, func(at time.Time) bool { return now.Sub(at) > workingWithin })
	if !w.lastWriteAt.IsZero() && !within(w.lastWriteAt, now, promptSettles) {
		w.settled = true
	}

	// judge
	switch {
	case w.called:
		return StateWaiting
	case len(w.writes) >= workingWrites:
		return StateWorking
	}

	return StateIdle
}

// Counts a write as work unless it echoes what was just typed. A ring makes the shell wait on the person, unless it answers a key, as a shell rings on a completion that found nothing.
func (w *work) heard(said string, now time.Time) {
	answersTyping := within(w.typedAt, now, echoAfterInput)
	w.lastWriteAt = now
	if w.settled && !answersTyping {
		w.writes = append(w.writes, now)
	}
	if w.attention.scan([]byte(said)) && !answersTyping {
		w.called = true
	}
}

// Notes that the person typed, which ends a wait on them.
func (w *work) typed(now time.Time) {
	w.typedAt = now
	w.typedByPersonAt = now
	w.called = false
}

// Reports whether the shell has said something and then gone quiet, with nothing typed either.
func (w *work) quiet(now time.Time) bool {
	return !w.lastWriteAt.IsZero() && !within(w.lastWriteAt, now, promptSettles) && !within(w.typedAt, now, promptSettles)
}

// Reports whether a moment is less than the span before now. A moment that never was is not.
func within(since, now time.Time, span time.Duration) bool {
	return !since.IsZero() && now.Sub(since) < span
}
