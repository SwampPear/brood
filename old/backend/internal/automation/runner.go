package automation

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/utils/apperr"
	"github.com/SwampPear/brood/backend/internal/utils/fs"
)

const runsFile = ".brood/automations/runs.json"

const keptRuns = 200

const (
	// Pending is a step waiting on the nodes it comes after.
	Pending agent.Outcome = "pending"
	// Skipped is a node that did not run: a trigger that did not fire, or a step after one that did not end well.
	Skipped agent.Outcome = "skipped"
	// NotChosen is a step that did not run because no decision before it chose it, and a step after only such steps.
	NotChosen agent.Outcome = "not chosen"
)

// EventKind is the event an automation's step is started by.
const EventKind = "automation"

type StepRun struct {
	Node      string        `json:"node"`
	Session   string        `json:"session,omitempty"`
	StartedAt *time.Time    `json:"startedAt"`
	EndedAt   *time.Time    `json:"endedAt"`
	Outcome   agent.Outcome `json:"outcome"`
	Error     string        `json:"error,omitempty"`
	// Note is what the step's agent handed off, which the steps after it are told.
	Note string `json:"note,omitempty"`
	// Question is what the step's agent last asked the person, and Answer what they said; a question with no answer holds the step until one comes.
	Question string `json:"question,omitempty"`
	Answer   string `json:"answer,omitempty"`
	// Chose is the steps after a decision that it said the run goes on to.
	Chose []string `json:"chose,omitempty"`
	// Handed is what a decision handed each step it chose, of what it was handed itself.
	Handed map[string][]agent.Handoff `json:"handed,omitempty"`
}

// An Option is a step the run may go on to after a decision, and the agent it runs.
type Option struct {
	Step  string
	Agent string
	// Instructions are those of the agent the step runs, which say what work is the step's.
	Instructions string
}

// A Deciding is what a decision is asked: where it stands, its agent's instructions, what the steps before it handed it, and the options it chooses among.
type Deciding struct {
	Automation   string
	Step         string
	Instructions string
	Handoffs     []agent.Handoff
	Options      []Option
}

// A Chosen is a step a decision says the run goes on to, and what of the decision's handoffs that step is handed.
type Chosen struct {
	Step     string
	Handoffs []agent.Handoff
}

// Decide asks the decision model which options a run goes on to, any of them or none, and what of its handoffs each is handed.
type Decide func(ctx context.Context, deciding Deciding) ([]Chosen, error)

type Run struct {
	Automation string        `json:"automation"`
	ID         string        `json:"id"`
	Event      agent.Event   `json:"event"`
	StartedAt  time.Time     `json:"startedAt"`
	EndedAt    *time.Time    `json:"endedAt"`
	Outcome    agent.Outcome `json:"outcome"`
	// Steps are the run's nodes in the automation's order, triggers among them.
	Steps []StepRun `json:"steps"`
}

func (run *Run) step(node string) *StepRun {
	index := slices.IndexFunc(run.Steps, func(step StepRun) bool { return step.Node == node })
	if index < 0 {
		return nil
	}
	return &run.Steps[index]
}

type flight struct {
	project    string
	projectDir string
	automation Automation
	// decisions are the steps whose agent was a decision as the run started, each by its node's name.
	decisions map[string]agent.Agent
	// instructions are those of each step's agent as the run started, by its node's name, which a decision reads of the steps after it.
	instructions map[string]string
	run          Run
	// stopped is a run somebody stopped, so a step whose shell opens after that is ended at once.
	stopped bool
	// deciding is what the run's decisions are asked under, and stop ends it, as stopping the run and its ending do.
	deciding context.Context
	stop     context.CancelFunc
}

type Runner struct {
	agents *agent.Runner
	decide Decide
	// changed is told whenever a project's automation runs change, for the page to read them again.
	changed func()
	// failed is told what went wrong where no caller is waiting to be answered.
	failed func(err error)
	now    func() time.Time

	mutex   sync.Mutex
	running map[string]*flight
	runs    *fs.CappedList[Run]
}

type starting struct {
	node      Node
	startedBy []string
	handoffs  []agent.Handoff
}

// keepingSchedules makes room in a full log by the oldest run no schedule is measured from, so runs a connector started never push out the one an every trigger counts from.
func keepingSchedules(runs []Run) []Run {
	if len(runs) <= keptRuns {
		return runs
	}
	measured, oldest := map[string]bool{}, -1
	for index, run := range runs {
		if !isByConnector(run) && !measured[run.Automation] {
			measured[run.Automation] = true
			continue
		}
		oldest = index
	}
	if oldest < 0 {
		return runs
	}
	return slices.Delete(runs, oldest, oldest+1)
}

// copyOf is a run whose steps are its own, since a run in flight goes on changing the steps it holds.
func copyOf(run Run) Run {
	run.Steps = slices.Clone(run.Steps)
	return run
}

// NewRunner runs automations' steps through the agents' runner, and their decisions through decide.
func NewRunner(agents *agent.Runner, decide Decide, changed func(), failed func(err error), now func() time.Time) *Runner {
	if now == nil {
		now = time.Now
	}
	return &Runner{agents: agents, decide: decide, changed: changed, failed: failed, now: now, running: map[string]*flight{}, runs: fs.NewCappedList(runsFile, keptRuns, copyOf)}
}

// Runs is a project's automation runs, newest first. A run left running by a server that has since stopped is told as interrupted, with the steps it had not finished.
func (runner *Runner) Runs(projectDir string) ([]Run, error) {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	return runner.runsOf(projectDir)
}

func (runner *Runner) runsOf(projectDir string) ([]Run, error) {
	runs, err := runner.runs.Read(projectDir)
	for index := range runs {
		run := &runs[index]
		if run.Outcome != agent.Running || runner.running[run.ID] != nil {
			continue
		}
		run.Outcome = agent.Interrupted
		for step := range run.Steps {
			switch run.Steps[step].Outcome {
			case agent.Running:
				run.Steps[step].Outcome = agent.Interrupted
			case Pending:
				run.Steps[step].Outcome = Skipped
			}
		}
	}
	return runs, err
}

// log writes a run in flight into its project's log. Called with the mutex held.
func (runner *Runner) log(one *flight) {
	runs, err := runner.runs.Read(one.projectDir)
	if err == nil {
		if index := slices.IndexFunc(runs, func(run Run) bool { return run.ID == one.run.ID }); index >= 0 {
			runs[index] = one.run
		} else {
			runs = append([]Run{one.run}, runs...)
		}
		err = runner.runs.Write(one.projectDir, runs)
	}
	if err != nil && runner.failed != nil {
		runner.failed(fmt.Errorf("logging automation run %s: %w", one.run.ID, err))
	}
	if runner.changed != nil {
		runner.changed()
	}
}

// Run starts an automation now from the triggers named, or from all of them when none is named, as Run Now does. A trigger not fired is skipped, and with it every step after it.
func (runner *Runner) Run(project, projectDir, name string, event agent.Event, fired []string) (Run, error) {
	runner.mutex.Lock()
	automation, err := Read(projectDir, name)
	if err == nil && automation.Problem != "" {
		err = apperr.Invalidf("%s", automation.Problem)
	}
	decisions, instructions := map[string]agent.Agent{}, map[string]string{}
	var agents map[string]agent.Agent
	if err == nil {
		agents, err = agentsOf(projectDir, automation.Nodes)
	}
	for step, one := range agents {
		instructions[step] = one.Instructions
		if one.Type == agent.DecisionType && one.Problem == "" {
			decisions[step] = one
		}
	}
	var runs []Run
	if err == nil {
		runs, err = runner.runsOf(projectDir)
	}
	if err == nil && slices.ContainsFunc(runs, func(run Run) bool { return run.Automation == name && run.Outcome == agent.Running }) {
		err = apperr.Takenf("%s is already running.", name)
	}
	if err != nil {
		runner.mutex.Unlock()
		return Run{}, err
	}
	// Round(0) drops the monotonic reading, as a run read from the file has none: with it, a schedule measured from this start would not count the time the machine slept.
	now := runner.now().Round(0)
	deciding, stop := context.WithCancel(context.Background())
	one := &flight{project: project, projectDir: projectDir, automation: automation, decisions: decisions, instructions: instructions, deciding: deciding, stop: stop, run: Run{Automation: name, ID: "automation-" + rand.Text(), Event: event, StartedAt: now, Outcome: agent.Running, Steps: []StepRun{}}}
	for _, node := range automation.Nodes {
		step := StepRun{Node: node.Name, Outcome: Pending}
		if node.Kind() == TriggerNode {
			step.Outcome = Skipped
			if fired == nil || slices.Contains(fired, node.Name) {
				step.Outcome, step.StartedAt, step.EndedAt = agent.Ended, &now, &now
				// What a connector saw is handed to the steps after its trigger; a schedule's subject, its interval, tells them nothing.
				if event.Kind != EveryKind {
					step.Note = event.Subject
				}
			}
		}
		one.run.Steps = append(one.run.Steps, step)
	}
	runner.running[one.run.ID] = one
	starts := runner.settled(one)
	if err := runner.runs.Write(projectDir, keepingSchedules(append([]Run{one.run}, runs...))); err != nil {
		stop()
		delete(runner.running, one.run.ID)
		runner.mutex.Unlock()
		return Run{}, err
	}
	if runner.changed != nil {
		runner.changed()
	}
	started := copyOf(one.run)
	runner.mutex.Unlock()
	for _, start := range starts {
		runner.start(one, start.node, start.startedBy, start.handoffs)
	}
	return started, nil
}

// Stop ends an automation's run in flight: each step not yet started is skipped, each one going has its shell ended, as stopping an agent's run does, and a decision still being asked fails.
func (runner *Runner) Stop(projectDir, name string) error {
	runner.mutex.Lock()
	id := ""
	for one, flight := range runner.running {
		if flight.projectDir == projectDir && flight.automation.Name == name {
			id, flight.stopped = one, true
			flight.stop()
		}
	}
	runner.mutex.Unlock()
	if id == "" {
		return apperr.NotFoundf("%s is not running.", name)
	}
	sessions := []string{}
	runner.advance(id, func(run *Run) {
		for index := range run.Steps {
			switch step := &run.Steps[index]; step.Outcome {
			case Pending:
				step.Outcome = Skipped
			case agent.Running:
				if step.Session != "" {
					sessions = append(sessions, step.Session)
				}
			}
		}
	})
	for _, session := range sessions {
		runner.agents.Finish(session)
	}
	return nil
}

// Answer hands what the person says to a step's agent through tell, which is given the agent's session. An answer to the question named is logged on the step once told, and starts the run's clocks again; it is refused when that question is no longer the one waiting, as when another window answered it first. An answer naming no question is for an agent that stopped to wait without asking: it is told and nothing else changes.
func (runner *Runner) Answer(projectDir, name, node, question, answer string, tell func(session string) error) error {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return apperr.Invalidf("Say something: the answer is empty.")
	}
	runner.mutex.Lock()
	id, session, waiting := "", "", ""
	for one, flight := range runner.running {
		if flight.projectDir != projectDir || flight.automation.Name != name {
			continue
		}
		if step := flight.run.step(node); step != nil && step.Outcome == agent.Running {
			id, session = one, step.Session
			if step.Answer == "" {
				waiting = step.Question
			}
		}
	}
	runner.mutex.Unlock()
	if session == "" {
		return apperr.NotFoundf("%s has no agent at work on %s to answer.", name, node)
	}
	if question != waiting {
		return apperr.Takenf("That is no longer what %s waits on: the inbox shows what is.", node)
	}
	if err := tell(session); err != nil || question == "" {
		return err
	}
	runner.advance(id, func(run *Run) {
		if step := run.step(node); step.Question == question && step.Answer == "" {
			step.Answer = answer
		}
	})
	runner.agents.Answered(session)
	return nil
}

// advance makes a change to a run in flight, then settles and logs it, and starts each step made ready.
func (runner *Runner) advance(id string, change func(run *Run)) {
	runner.mutex.Lock()
	one := runner.running[id]
	if one == nil {
		runner.mutex.Unlock()
		return
	}
	if change != nil {
		change(&one.run)
	}
	starts := runner.settled(one)
	runner.log(one)
	runner.mutex.Unlock()
	for _, start := range starts {
		runner.start(one, start.node, start.startedBy, start.handoffs)
	}
}

// settled settles a run in flight, ends it once no step is left to wait on, and answers the steps made ready with what starts each. Called with the mutex held.
func (runner *Runner) settled(one *flight) []starting {
	ready := settle(&one.run, one.automation.Nodes, one.decisions, runner.now())
	if finished(one.run) {
		ended := runner.now()
		one.run.EndedAt, one.run.Outcome = &ended, outcomeOf(one.run)
		one.stop()
		delete(runner.running, one.run.ID)
	}
	starts := []starting{}
	for _, node := range ready {
		start := starting{node: node, startedBy: startedBy(one.decisions, one.run, node)}
		for _, before := range start.startedBy {
			start.handoffs = withHandoffsOf(start.handoffs, one.decisions, one.run, before, node.Name)
		}
		starts = append(starts, start)
	}
	return starts
}

// startedBy is the nodes before a step that started it: each ended and, where it is a decision, chose the step.
func startedBy(decisions map[string]agent.Agent, run Run, node Node) []string {
	started := []string{}
	for _, after := range node.After {
		if run.step(after).Outcome == agent.Ended && continues(decisions, run, after, node.Name) {
			started = append(started, after)
		}
	}
	return started
}

// withHandoffsOf adds what a node that ended hands the step after it: a step's own note, and from a decision what it handed that step of what it was handed itself, the same note once.
func withHandoffsOf(handoffs []agent.Handoff, decisions map[string]agent.Agent, run Run, ended, next string) []agent.Handoff {
	handed := run.step(ended).Handed[next]
	if _, decides := decisions[ended]; !decides && run.step(ended).Note != "" {
		handed = []agent.Handoff{{Step: ended, Note: run.step(ended).Note}}
	}
	for _, handoff := range handed {
		if !slices.Contains(handoffs, handoff) {
			handoffs = append(handoffs, handoff)
		}
	}
	return handoffs
}

// settle moves each pending step as far as the nodes before it allow, and answers the steps made ready to start. A step after a node that did not end well is skipped at once. Otherwise it waits for every node before it, then starts when one of them ended and let it continue, and is not chosen when none did.
func settle(run *Run, nodes []Node, decisions map[string]agent.Agent, now time.Time) []Node {
	ready := []Node{}
	for settling := true; settling; {
		settling = false
		for _, node := range nodes {
			step := run.step(node.Name)
			if step.Outcome != Pending {
				continue
			}
			waiting, chosen := false, len(node.After) == 0
			for _, after := range node.After {
				switch run.step(after).Outcome {
				case agent.Ended:
					chosen = chosen || continues(decisions, *run, after, node.Name)
				case NotChosen:
				case Pending, agent.Running:
					waiting = true
				default:
					step.Outcome = Skipped
				}
			}
			switch {
			case step.Outcome == Skipped:
				settling = true
			case waiting:
			case chosen:
				step.Outcome, step.StartedAt = agent.Running, &now
				ready = append(ready, node)
			default:
				step.Outcome, settling = NotChosen, true
			}
		}
	}
	return ready
}

// continues says whether a node that ended lets a step after it continue: a decision lets only the steps it chose, and any other node the step after it.
func continues(decisions map[string]agent.Agent, run Run, ended, next string) bool {
	_, decides := decisions[ended]
	return !decides || slices.Contains(run.step(ended).Chose, next)
}

// optionsOf is the steps a decision chooses among, those that come after it, in the file's order.
func optionsOf(nodes []Node, instructions map[string]string, decision Node) []Option {
	options := []Option{}
	for _, next := range nodes {
		if slices.Contains(next.After, decision.Name) {
			options = append(options, Option{Step: next.Name, Agent: next.Agent, Instructions: instructions[next.Name]})
		}
	}
	return options
}

func finished(run Run) bool {
	return !slices.ContainsFunc(run.Steps, func(step StepRun) bool {
		return step.Outcome == Pending || step.Outcome == agent.Running
	})
}

func outcomeOf(run Run) agent.Outcome {
	outcome := agent.Ended
	for _, step := range run.Steps {
		switch step.Outcome {
		case agent.Interrupted:
			return agent.Interrupted
		case agent.Failed, agent.TimedOut:
			outcome = agent.Failed
		}
	}
	return outcome
}

// decided asks a decision which of the steps after it the run goes on to and what of the notes handed to it each is handed, by its agent's instructions, and ends it having chosen them. One with no step after it is not asked, and one that cannot be answered fails, which skips the steps after it.
func (runner *Runner) decided(one *flight, node Node, decision agent.Agent, handoffs []agent.Handoff) {
	options := optionsOf(one.automation.Nodes, one.instructions, node)
	chose, handed, err := []string{}, map[string][]agent.Handoff{}, error(nil)
	if len(options) > 0 {
		var answered []Chosen
		answered, err = runner.decide(one.deciding, Deciding{Automation: one.automation.Name, Step: node.Name, Instructions: decision.Instructions, Handoffs: handoffs, Options: options})
		for _, option := range options {
			if index := slices.IndexFunc(answered, func(chosen Chosen) bool { return chosen.Step == option.Step }); index >= 0 {
				chose, handed[option.Step] = append(chose, option.Step), answered[index].Handoffs
			}
		}
	}
	runner.advance(one.run.ID, func(run *Run) {
		step, ended := run.step(node.Name), runner.now()
		step.EndedAt, step.Outcome, step.Chose, step.Handed = &ended, agent.Ended, chose, handed
		if err != nil && one.deciding.Err() != nil {
			err = errors.New("It was stopped before the decision model answered.")
		}
		if err != nil {
			step.Outcome, step.Error, step.Chose, step.Handed = agent.Failed, err.Error(), nil, nil
		}
	})
}

// start runs one step: one whose agent is a decision is asked apart, so the steps beside it do not wait on its answer, and any other runs the agent it names, told what the steps before it handed off. A step that cannot start fails, which skips the steps after it.
func (runner *Runner) start(one *flight, node Node, startedBy []string, handoffs []agent.Handoff) {
	if decision, decides := one.decisions[node.Name]; decides {
		go runner.decided(one, node, decision, handoffs)
		return
	}
	event := agent.Event{Kind: EventKind, Subject: subjectOf(one.automation.Name, node, startedBy), Handoffs: handoffs}
	told := agent.Told{
		Asked: func(question string) {
			runner.advance(one.run.ID, func(run *Run) {
				step := run.step(node.Name)
				step.Question, step.Answer = question, ""
			})
		},
		Ended: func(ended agent.Run) {
			runner.advance(one.run.ID, func(run *Run) {
				step := run.step(node.Name)
				step.Session, step.EndedAt, step.Outcome, step.Error, step.Note = ended.Session, ended.EndedAt, ended.Outcome, ended.Error, ended.Note
			})
		},
	}
	started, err := runner.agents.RunThen(one.project, one.projectDir, node.Agent, event, told)
	stopped := false
	runner.advance(one.run.ID, func(run *Run) {
		step := run.step(node.Name)
		if err != nil {
			ended := runner.now()
			step.EndedAt, step.Outcome, step.Error = &ended, agent.Failed, err.Error()
		} else if step.Session == "" {
			step.Session, stopped = started.Session, one.stopped
		}
	})
	if stopped {
		runner.agents.Finish(started.Session)
	}
}

// subjectOf tells a step where it stands: which automation, and the nodes before it that started it, every one of which ended. A step before it that was not chosen is left out.
func subjectOf(automation string, node Node, startedBy []string) string {
	subject := "automation " + automation + ", step " + node.Name
	if len(startedBy) > 0 {
		subject += ", after " + strings.Join(startedBy, ", ") + ", each ended"
	}
	return subject
}

// Rename moves an automation's file to a new name and files its past runs under that name, refusing while it runs.
func (runner *Runner) Rename(projectDir, from, to string) error {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	fromFile, toFile, err := store.RenameFiles(projectDir, from, to)
	if err != nil || from == to {
		return err
	}
	runs, err := runner.runsOf(projectDir)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(runs, func(run Run) bool { return run.Automation == from && run.Outcome == agent.Running }) {
		return apperr.Takenf("%s is running: rename it once its run ends.", from)
	}
	logged, err := runner.runs.Read(projectDir)
	if err != nil {
		return err
	}
	for index := range logged {
		if logged[index].Automation == from {
			logged[index].Automation = to
		}
	}
	if err := os.Rename(fromFile, toFile); err != nil {
		return err
	}
	if err := runner.runs.Write(projectDir, logged); err != nil {
		return errors.Join(err, os.Rename(toFile, fromFile))
	}
	if runner.changed != nil {
		runner.changed()
	}
	return nil
}
