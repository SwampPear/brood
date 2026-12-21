package automations

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/SwampPear/brood/brood/src/lib/agents"
)

// A run's nodes, and what its decisions were as it started.
type plan struct {
	nodes     []Node
	decisions []decision
}

// A step that was started and is over, and what makes its step in the run say how it came out.
type stepDone struct {
	step   string
	finish func(*StepRun)
}

// Follows a run to its end: starts each step made ready, waits for one to be over, and settles the rest again. It leaves the run as it stands once brood is stopping, so no shell opens after the rest are closed.
func (r *Runner) follow(id string, plan plan, stop <-chan struct{}, startAgent StartAgent) {
	// room for every step, so one that is over after the run is let go does not wait to say so
	done := make(chan stepDone, len(plan.nodes))
	for {
		ready, isGoing := r.advance(id, plan.nodes)
		if !isGoing || r.isClosing() {
			return
		}
		for _, start := range ready {
			r.start(id, plan, start, startAgent, done)
		}
		if len(ready) > 0 {
			continue // one that could not start settles those after it
		}

		select {
		case <-stop:
			r.endSteps(id, plan)
		case over := <-done:
			r.change(id, func(run *Run) {
				if step := stepOf(run.Steps, over.step); step != nil && !step.isOver() {
					over.finish(step)
				}
			})
		}
	}
}

// Settles a run and returns the steps made ready, and whether the run is still going: it is not once every step is over, or it was let go.
func (r *Runner) advance(id string, nodes []Node) ([]Start, bool) {
	var ready []Start
	isGoing := false
	r.change(id, func(run *Run) {
		starts := Settle(run.Automation, nodes, run.Steps)
		if slices.ContainsFunc(run.Steps, func(step StepRun) bool { return !step.isOver() }) {
			ready, isGoing = starts, true
			return
		}
		ended := now()
		run.EndedAt, run.Outcome = &ended, outcomeOf(run.Steps)
	})

	return ready, isGoing
}

// Starts a step made ready: asks its decision, runs its automation, or runs its agent.
func (r *Runner) start(id string, plan plan, start Start, startAgent StartAgent, done chan<- stepDone) {
	at := slices.IndexFunc(plan.decisions, func(one decision) bool { return one.step == start.Node.Name })
	switch {
	case at >= 0:
		go func() {
			chose, err := plan.decisions[at].decide(r.models, start.Handoffs)
			done <- stepDone{step: start.Node.Name, finish: func(step *StepRun) { finishDecision(step, chose, err) }}
		}()
	case start.Node.Automation != "":
		r.startNested(id, start, startAgent, done)
	default:
		r.startAgentStep(id, start, startAgent, done)
	}
}

// Changes a run still going, logs it when that changed it, tells whoever waits for its end once it is over, and lets it go then.
func (r *Runner) change(id string, work func(*Run)) {
	r.lock.Lock()
	defer r.lock.Unlock()

	// change it
	one, isGoing := r.going[id]
	if !isGoing {
		return
	}
	before, _ := json.Marshal(one.run)
	work(&one.run)
	if after, _ := json.Marshal(one.run); bytes.Equal(before, after) {
		return
	}

	// log it, and let it go once it is over
	if err := writeRun(one.project, one.run); err != nil {
		fmt.Fprintf(os.Stderr, "brood: the run %s was not logged: %v\n", id, err)
	}
	if one.run.Outcome != agents.OutcomeRunning {
		if one.ended != nil {
			one.ended <- one.run
		}
		delete(r.going, id)
	}
	r.tellPages()
}

// Returns the folder of the project a run is going in, and whether it is going.
func (r *Runner) projectOf(id string) (string, bool) {
	r.lock.Lock()
	defer r.lock.Unlock()

	one, isGoing := r.going[id]
	if !isGoing {
		return "", false
	}

	return one.project, true
}

// Reports whether brood is stopping.
func (r *Runner) isClosing() bool {
	r.lock.Lock()
	defer r.lock.Unlock()

	return r.closing
}
