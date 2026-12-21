package agents

import (
	"fmt"
	"os"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/terminal"
)

// How often a run that is going is looked at.
const tendEvery = 250 * time.Millisecond

// How long a run has been going and idle, not counting while it waits on the person's answer.
type clocks struct {
	last   time.Time
	going  time.Duration
	idle   time.Duration
	worked bool // its agent has started working
}

// Follows a run until its shell goes, ending the shell once the run is over, and logs how it ended.
func (r *Runner) follow(session string, ended <-chan terminal.Departure) {
	tick := time.NewTicker(tendEvery)
	defer tick.Stop()

	timed := clocks{last: time.Now()}
	ending := false
	for {
		select {
		case why := <-ended:
			r.end(session, func(one *going) Run { return finished(one, why) })
			return
		case <-tick.C:
			// off this goroutine, since a shell that ignores the hang-up is given a moment before it is killed
			if !ending && r.isOver(session, &timed) {
				ending = true
				go r.shells.Finish(session)
			}
		}
	}
}

// Moves a run's clocks on, says so when it is newly stuck or no longer is, and reports whether it has to end: its agent handed off, it ran out of time, or its agent worked and then sat idle too long.
func (r *Runner) isOver(session string, timed *clocks) bool {
	// move its clocks on
	state, running := r.shells.StateOf(session)
	if !running {
		return false
	}
	asking := r.inbox.IsAsking(session)
	timed.tick(time.Now(), state, asking)

	// find the run
	r.lock.Lock()
	defer r.lock.Unlock()
	one, isGoing := r.going[session]
	if !isGoing {
		return false
	}

	// judge it
	neverStarted := !timed.worked && timed.going >= r.limits.Start
	stuck := !asking && (state == terminal.StateWaiting || neverStarted)
	if stuck != one.stuck {
		one.stuck = stuck
		r.tellPages()
	}
	one.timedOut = timed.going >= r.limits.Time

	return one.handedOff != nil || one.timedOut || timed.idle >= r.limits.Idle
}

// Counts the time since the clocks were last moved on.
func (c *clocks) tick(now time.Time, state terminal.State, asking bool) {
	passed := now.Sub(c.last)
	c.last = now
	c.worked = c.worked || state == terminal.StateWorking
	if !asking {
		c.going += passed
	}
	if c.worked && state == terminal.StateIdle && !asking {
		c.idle += passed
	} else {
		c.idle = 0
	}
}

// Takes a run from those going, logs it as finish says it ended, and tells whoever waits for its end. One already taken, as with its project, is left alone.
func (r *Runner) end(session string, finish func(*going) Run) {
	r.lock.Lock()
	defer r.lock.Unlock()

	one, isGoing := r.going[session]
	if !isGoing {
		return
	}
	delete(r.going, session)
	run := finish(one)
	if err := writeRun(one.project, run); err != nil {
		fmt.Fprintf(os.Stderr, "brood: the run %s was not logged: %v\n", session, err)
	}
	one.ended <- run
	close(one.ended)
	r.tellPages()
}

// Returns a run as it ended, from what its agent handed off and why its shell went.
func finished(one *going, why terminal.Departure) Run {
	run := one.run
	ended := now()
	run.EndedAt = &ended
	run.Outcome = OutcomeEnded

	switch {
	case one.handedOff != nil && one.handedOff.Failed:
		run = failed(run, "Its agent said it could not do the work.")
	case one.handedOff != nil:
	case one.timedOut:
		run.Outcome = OutcomeTimedOut
	case why.Reason == terminal.ReasonStopping:
		run.Outcome = OutcomeInterrupted
	case why.Reason == terminal.ReasonExited && why.Code != 0:
		run = failed(run, fmt.Sprintf("The agent exited with status %d.", why.Code))
	}
	if one.handedOff != nil {
		run.Note = &one.handedOff.Note
	}

	return run
}

// Returns a run as one that failed now, for this reason.
func failed(run Run, why string) Run {
	ended := now()
	run.EndedAt = &ended
	run.Outcome = OutcomeFailed
	run.Error = &why

	return run
}
