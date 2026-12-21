package automations

import (
	"fmt"
	"slices"
	"strings"

	"github.com/SwampPear/brood/brood/src/lib/agents"
)

// Returns where a node stands as a run starts: a trigger has fired, with what it saw as its note, or is skipped, and any other node waits.
func firstStep(node Node, fired *Firing, at uint64) StepRun {
	switch {
	case node.Trigger == nil:
		return StepRun{Node: node.Name, Outcome: StepPending}
	case fired == nil:
		return StepRun{Node: node.Name, StartedAt: &at, EndedAt: &at, Outcome: StepEnded}
	case fired.Trigger != node.Name:
		return StepRun{Node: node.Name, Outcome: StepSkipped}
	}

	return StepRun{Node: node.Name, StartedAt: &at, EndedAt: &at, Outcome: StepEnded, Note: fired.Subject}
}

// Starts a step's agent, and says how its run ended once it has. One that cannot start fails its step.
func (r *Runner) startAgentStep(id string, start Start, startAgent StartAgent, done chan<- stepDone) {
	// start it
	projectFolder, isGoing := r.projectOf(id)
	if !isGoing {
		return
	}
	name := start.Node.Name
	started, ended, err := startAgent(projectFolder, start.Node.Agent, agents.Cause{StartedBy: &start.StartedBy, Handoffs: start.Handoffs})

	// say so in its step
	r.change(id, func(run *Run) {
		switch step := stepOf(run.Steps, name); {
		case err != nil:
			fail(step, agents.OutcomeFailed, err.Error())
		default:
			step.Session = &started.Session
		}
	})
	if err != nil {
		return
	}

	// wait for its end
	go func() {
		agentRun, told := <-ended
		done <- stepDone{step: name, finish: func(step *StepRun) {
			if !told {
				fail(step, agents.OutcomeInterrupted, "")
				return
			}
			step.EndedAt, step.Outcome, step.Error, step.Note = agentRun.EndedAt, StepOutcome(agentRun.Outcome), agentRun.Error, agentRun.Note
		}}
	}()
}

// Starts the automation a step runs, from its input, and says how that run ended once it has. One that cannot start fails its step.
func (r *Runner) startNested(id string, start Start, startAgent StartAgent, done chan<- stepDone) {
	// start it
	projectFolder, isGoing := r.projectOf(id)
	if !isGoing {
		return
	}
	name := start.Node.Name
	output, ended, err := r.runNested(projectFolder, start, startAgent)
	if err != nil {
		r.change(id, func(run *Run) { fail(stepOf(run.Steps, name), agents.OutcomeFailed, err.Error()) })
		return
	}

	// wait for its end
	go func() {
		nested, told := <-ended
		done <- stepDone{step: name, finish: func(step *StepRun) {
			if !told {
				fail(step, agents.OutcomeInterrupted, "")
				return
			}
			finishNested(step, nested, output)
		}}
	}()
}

// Runs an automation as a step of another, from its input with the notes the step was handed, and returns its output's name and what says how its run ended.
func (r *Runner) runNested(projectFolder string, start Start, startAgent StartAgent) (string, <-chan Run, error) {
	// find its input and its output
	name := start.Node.Automation
	automation, err := Read(projectFolder, name)
	if err != nil {
		return "", nil, err
	}
	input := slices.IndexFunc(automation.Nodes, func(node Node) bool { return node.Trigger != nil && node.Trigger.Kind == TriggerInput })
	output := slices.IndexFunc(automation.Nodes, func(node Node) bool { return node.IsOutput })
	if input < 0 || output < 0 {
		return "", nil, fmt.Errorf("%s has no input and output to run as a step by", name)
	}

	// start it from its input
	fired := Firing{Trigger: automation.Nodes[input].Name, StartedBy: &start.StartedBy}
	if len(start.Handoffs) > 0 {
		notes := []string{}
		for _, handed := range start.Handoffs {
			notes = append(notes, handed.Note)
		}
		subject := strings.Join(notes, "\n\n")
		fired.Subject = &subject
	}
	ended := make(chan Run, 1)
	_, err = r.begin(projectFolder, name, &fired, ended, startAgent)

	return automation.Nodes[output].Name, ended, err
}

// Makes a step that ran an automation say how that run ended, and hand on what reached its output. A run that ended without reaching its output failed the step.
func finishNested(step *StepRun, nested Run, output string) {
	step.EndedAt, step.Outcome = nested.EndedAt, StepOutcome(nested.Outcome)
	for _, one := range nested.Steps {
		if one.Error != nil {
			step.Error = one.Error
			break
		}
	}
	out := stepOf(nested.Steps, output)
	reached := out != nil && out.Outcome == StepEnded
	if nested.Outcome == agents.OutcomeEnded && !reached {
		fail(step, agents.OutcomeFailed, nested.Automation+" ended without reaching its output.")
		step.EndedAt = nested.EndedAt
	}
	if out != nil {
		step.Note = out.Note
	}
}

// Makes a step that asked a decision say which steps it chose, or why it could not be asked.
func finishDecision(step *StepRun, chose []Chosen, err error) {
	if err != nil {
		fail(step, agents.OutcomeFailed, err.Error())
		return
	}
	ended := now()
	step.EndedAt, step.Outcome, step.Chose = &ended, StepEnded, chose
}

// Ends a step now as one that did not end well, for this reason when there is one.
func fail(step *StepRun, outcome agents.Outcome, why string) {
	ended := now()
	step.EndedAt, step.Outcome = &ended, StepOutcome(outcome)
	if why != "" {
		step.Error = &why
	}
}

// Ends a run's steps on the person's word: those not started are skipped, a decision being asked is interrupted, and the shells and the automations of those going are ended, which ends their steps.
func (r *Runner) endSteps(id string, plan plan) {
	// mark the steps, and find what is going
	sessions, nested := []string{}, []string{}
	r.change(id, func(run *Run) {
		for i := range run.Steps {
			step := &run.Steps[i]
			isDecision := slices.ContainsFunc(plan.decisions, func(one decision) bool { return one.step == step.Node })
			switch {
			case step.Outcome == StepPending:
				step.Outcome = StepSkipped
			case step.Outcome != StepRunning:
			case isDecision:
				fail(step, agents.OutcomeInterrupted, "It was stopped before the decision model answered.")
			case step.Session != nil:
				sessions = append(sessions, *step.Session)
			default:
				nested = append(nested, nodeNamed(plan.nodes, step.Node).Automation)
			}
		}
	})

	// end it
	projectFolder, isGoing := r.projectOf(id)
	for _, name := range nested {
		if isGoing && name != "" {
			_ = r.Stop(projectFolder, name) // one that ended as it was stopped has nothing left to stop
		}
	}
	for _, session := range sessions {
		// off this goroutine, since a shell that ignores the hang-up is given a moment before it is killed
		go r.shells.Finish(session)
	}
}
