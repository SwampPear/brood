package agents

import (
	"crypto/rand"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/events"
	"github.com/SwampPear/brood/brood/src/lib/inbox"
	"github.com/SwampPear/brood/brood/src/lib/terminal"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// How long a run may take, not counting while it waits on the person's answer.
type Limits struct {
	Time  time.Duration // how long it may go on
	Idle  time.Duration // how long an agent that has worked may sit idle: an interactive one waits for more rather than exiting
	Start time.Duration // how long an agent has to start working before its run is taken to be stuck, as at a login or a question about trust
}

// The limits of the runs of a runner made from now on.
var DefaultLimits = Limits{Time: time.Hour, Idle: 5 * time.Minute, Start: time.Minute}

// A run that is going.
type going struct {
	project   string // the project's folder
	run       Run
	handedOff *HandOff // what its agent said as it ended the run, once it has
	timedOut  bool
	stuck     bool // somebody has to look at its terminal
}

// Runs agents in shells no page asked for, and logs how each run went.
type Runner struct {
	shells *terminal.Shells
	inbox  *inbox.Inbox
	events *events.Feed
	lock   sync.Mutex
	limits Limits
	going  map[string]*going // by session; the lock is held while the log is written, so a project being deleted is not written to
}

// Returns a runner with no runs going, which tells the events when a run starts, ends or is stuck.
func NewRunner(shells *terminal.Shells, asked *inbox.Inbox, feed *events.Feed) *Runner {
	return &Runner{shells: shells, inbox: asked, events: feed, limits: DefaultLimits, going: map[string]*going{}}
}

// Runs a project's agent now, in the shell openingFor describes for it and its session, and returns the run as it was logged. One whose shell cannot start is logged as failed as well as refused, and one whose file cannot run is only refused.
func (r *Runner) Run(projectFolder, name string, openingFor func(Agent, string) (terminal.Opening, error)) (Run, error) {
	// find an agent that can run
	agent, err := Read(projectFolder, name)
	if err != nil {
		return Run{}, err
	}
	if refusal := agent.Refusal(); refusal != "" {
		return Run{}, fmt.Errorf("%s", refusal)
	}
	if agent.IsDecision {
		return Run{}, fmt.Errorf("%s is a decision, which runs only as a step of an automation, where it chooses among the steps after it", name)
	}

	// log the run
	run := Run{Agent: agent.Name, Session: "agent-" + rand.Text(), TerminalAgent: agent.TerminalAgent, Model: agent.Model, StartedAt: now(), Outcome: OutcomeRunning}
	if err := r.begin(projectFolder, run); err != nil {
		return Run{}, err
	}
	r.tellPages()

	// start its shell
	opening, err := openingFor(agent, run.Session)
	var ended <-chan terminal.Departure
	if err == nil {
		ended, err = r.shells.Start(run.Session, opening)
	}
	if err != nil {
		r.end(run.Session, func(one *going) Run { return failed(one.run, err.Error()) })
		return Run{}, err
	}
	go r.follow(run.Session, ended)

	return run, nil
}

// Logs a run as it starts and keeps it among those going. An agent runs once at a time in a project.
func (r *Runner) begin(projectFolder string, run Run) error {
	r.lock.Lock()
	defer r.lock.Unlock()

	for _, one := range r.going {
		if one.project == projectFolder && one.run.Agent == run.Agent {
			return failure.Taken("%s is already running", run.Agent)
		}
	}
	if err := writeRun(projectFolder, run); err != nil {
		return err
	}
	r.going[run.Session] = &going{project: projectFolder, run: run}

	return nil
}

// Returns a project's runs, newest first. One logged as running that is not going went with a brood that stopped.
func (r *Runner) Runs(projectFolder string) ([]Run, error) {
	r.lock.Lock()
	defer r.lock.Unlock()

	runs, err := readRuns(projectFolder)
	for i := range runs {
		if _, isGoing := r.going[runs[i].Session]; runs[i].Outcome == OutcomeRunning && !isGoing {
			runs[i].Outcome = OutcomeInterrupted
		}
	}

	return runs, err
}

// Returns a project's runs that need somebody to look at their terminal, oldest first.
func (r *Runner) Stuck(projectFolder string) []Run {
	r.lock.Lock()
	defer r.lock.Unlock()

	runs := []Run{}
	for _, one := range r.going {
		if one.project == projectFolder && one.stuck {
			runs = append(runs, one.run)
		}
	}
	slices.SortFunc(runs, func(a, b Run) int { return int(a.StartedAt) - int(b.StartedAt) })

	return runs
}

// Returns the agent a session's shell is a run of, and whether it is one.
func (r *Runner) AgentOf(session string) (string, bool) {
	r.lock.Lock()
	defer r.lock.Unlock()

	one, isRun := r.going[session]
	if !isRun {
		return "", false
	}

	return one.run.Agent, true
}

// Follows a project's runs to its new folder, where they are logged as they end.
func (r *Runner) ProjectMoved(from, to string) {
	r.lock.Lock()
	defer r.lock.Unlock()

	for _, one := range r.going {
		if one.project == from {
			one.project = to
		}
	}
}

// Lets a project's runs go unlogged, since its folder is being deleted.
func (r *Runner) ForgetProject(projectFolder string) {
	r.lock.Lock()
	defer r.lock.Unlock()

	for session, one := range r.going {
		if one.project == projectFolder {
			delete(r.going, session)
		}
	}
}

// Tells every page the agents' runs changed.
func (r *Runner) tellPages() {
	r.events.Publish(events.Event{Type: events.KindAgents})
}

// Returns the time as the logs and the pages count it: milliseconds since 1970.
func now() uint64 {
	return uint64(time.Now().UnixMilli())
}
