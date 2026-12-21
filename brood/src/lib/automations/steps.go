package automations

import (
	"slices"
	"strings"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/agents"
)

// How far a run has come with one node: one of these, or how the run of its agent stands.
type StepOutcome string

const (
	StepPending   StepOutcome = "pending"    // it waits on the nodes it comes after
	StepSkipped   StepOutcome = "skipped"    // a trigger that did not fire, or a step after a node that did not end well
	StepNotChosen StepOutcome = "not chosen" // a step no decision before it went on to, as with one after only such steps
	StepRunning               = StepOutcome(agents.OutcomeRunning)
	StepEnded                 = StepOutcome(agents.OutcomeEnded)
)

// A step a decision went on to, and what of the notes the decision was handed it handed on.
type Chosen struct {
	Step   string           `json:"step"`
	Handed []agents.Handoff `json:"handed"`
}

// How far a run has come with one node of its automation.
type StepRun struct {
	Node      string      `json:"node"`
	Session   *string     `json:"session"`   // its agent's shell, once that has started
	StartedAt *uint64     `json:"startedAt"` // milliseconds since 1970
	EndedAt   *uint64     `json:"endedAt"`
	Outcome   StepOutcome `json:"outcome"`
	Error     *string     `json:"error"`
	Note      *string     `json:"note"`  // what the steps after it are told
	Chose     []Chosen    `json:"chose"` // those a decision went on to; null for any other step
}

// A step made ready to start, and what the agent or the automation it runs is told.
type Start struct {
	Node      Node
	StartedBy string           // the automation, the step, and the steps it comes after that went on to it
	Handoffs  []agents.Handoff // what those steps handed it
}

// Moves each pending step as far as the nodes before it allow, and returns those made ready to start. A step is skipped as soon as a node before it did not end well. Otherwise it waits for them all, then starts if any went on to it, and is not chosen if none did. The output ends at once, with what it was handed as its note.
func Settle(automation string, nodes []Node, steps []StepRun) []Start {
	ready := []Start{}
	for settling := true; settling; {
		settling = false
		for _, node := range nodes {
			step := stepOf(steps, node.Name)
			if step == nil || step.Outcome != StepPending {
				continue
			}
			step.Outcome = standing(steps, node)
			switch {
			case step.Outcome == StepSkipped || step.Outcome == StepNotChosen:
				settling = true
			case step.Outcome == StepRunning && node.IsOutput:
				endOutput(step, handedTo(steps, node))
			case step.Outcome == StepRunning && node.Trigger == nil:
				started := now()
				step.StartedAt = &started
				ready = append(ready, Start{Node: node, StartedBy: startedBy(automation, steps, node), Handoffs: handedTo(steps, node)})
			}
		}
	}

	return ready
}

// Returns where a step stands given the nodes before it. A run is read as it is, so a node not in it counts as skipped.
func standing(steps []StepRun, node Node) StepOutcome {
	waiting, chosen := false, len(node.After) == 0
	for _, after := range node.After {
		before := stepOf(steps, after)
		switch {
		case before == nil:
			return StepSkipped
		case before.Outcome == StepEnded:
			chosen = chosen || before.goesOnTo(node.Name)
		case before.Outcome == StepNotChosen:
		case before.Outcome == StepPending || before.Outcome == StepRunning:
			waiting = true
		default:
			return StepSkipped
		}
	}
	switch {
	case waiting:
		return StepPending
	case chosen:
		return StepRunning
	}

	return StepNotChosen
}

// Ends the output as it starts, with the notes it was handed as its own.
func endOutput(step *StepRun, handed []agents.Handoff) {
	at := now()
	step.StartedAt, step.EndedAt, step.Outcome = &at, &at, StepEnded
	if len(handed) > 0 {
		notes := []string{}
		for _, one := range handed {
			notes = append(notes, one.Note)
		}
		note := strings.Join(notes, "\n\n")
		step.Note = &note
	}
}

// Returns what a step is told started it: the automation, the step, and the steps before it that went on to it.
func startedBy(automation string, steps []StepRun, node Node) string {
	said := automation + ", step " + node.Name
	names := []string{}
	for _, before := range wentOnTo(steps, node) {
		names = append(names, before.Node)
	}
	if len(names) > 0 {
		said += ", after " + strings.Join(names, ", ")
	}

	return said
}

// Returns what the steps before a node handed it, each note once, since two decisions can hand on the same one.
func handedTo(steps []StepRun, node Node) []agents.Handoff {
	handed := []agents.Handoff{}
	for _, before := range wentOnTo(steps, node) {
		for _, one := range before.handedOn(node.Name) {
			if !slices.Contains(handed, one) {
				handed = append(handed, one)
			}
		}
	}

	return handed
}

// Returns the steps a node comes after that ended and went on to it.
func wentOnTo(steps []StepRun, node Node) []*StepRun {
	went := []*StepRun{}
	for _, after := range node.After {
		before := stepOf(steps, after)
		if before != nil && before.Outcome == StepEnded && before.goesOnTo(node.Name) {
			went = append(went, before)
		}
	}

	return went
}

// Reports whether a step that ended lets a step after it go on: any step does, but a decision only those it chose.
func (s *StepRun) goesOnTo(next string) bool {
	return s.Chose == nil || slices.ContainsFunc(s.Chose, func(one Chosen) bool { return one.Step == next })
}

// Returns what a step hands a step after it: its note, or for a decision what it handed that step.
func (s *StepRun) handedOn(next string) []agents.Handoff {
	switch {
	case s.Chose != nil:
		for _, one := range s.Chose {
			if one.Step == next {
				return one.Handed
			}
		}
		return nil
	case s.Note != nil:
		return []agents.Handoff{{Step: s.Node, Note: *s.Note}}
	}

	return nil
}

// Reports whether a step is over: it neither waits nor is running.
func (s *StepRun) isOver() bool {
	return s.Outcome != StepPending && s.Outcome != StepRunning
}

// Returns the run's step for the node of that name, or none.
func stepOf(steps []StepRun, name string) *StepRun {
	at := slices.IndexFunc(steps, func(step StepRun) bool { return step.Node == name })
	if at < 0 {
		return nil
	}

	return &steps[at]
}

// Returns the time as the logs and the pages count it: milliseconds since 1970.
func now() uint64 {
	return uint64(time.Now().UnixMilli())
}
