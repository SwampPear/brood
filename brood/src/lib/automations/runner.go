package automations

import (
	"errors"
	"slices"
	"sync"

	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/events"
	"github.com/SwampPear/brood/brood/src/lib/models"
	"github.com/SwampPear/brood/brood/src/lib/terminal"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// Runs a project's agent for a cause, and returns its run and what says how it ended: the run once, or nothing when it was let go unlogged.
type StartAgent func(projectFolder, agent string, cause agents.Cause) (agents.Run, <-chan agents.Run, error)

// The one trigger that starts a run, and what it saw. A run by hand has none, and starts from every trigger.
type Firing struct {
	Trigger   string  // the node that fired
	Subject   *string // what the steps after the trigger are told: what was opened on GitHub, or what an automation that runs this one handed its step
	StartedBy *string // what was opened on GitHub, or the step of the automation that runs this one
}

// A run that is going.
type going struct {
	project string        // the project's folder
	run     Run           // as it was last logged
	stop    chan struct{} // told once to end the run
	ended   chan Run      // told how the run ended, for the step of another automation that runs it; nil for any other run
}

// Runs automations, each on a goroutine of its own that starts its steps and waits for them, and logs how each run went.
type Runner struct {
	agents  *agents.Runner
	shells  *terminal.Shells
	models  *models.Models
	events  *events.Feed
	lock    sync.Mutex
	going   map[string]*going // by the run's id; the lock is held while the log is written, so a project being deleted is not written to
	closing bool              // brood is stopping, so no step starts
}

// Returns a runner with no runs going, whose steps are runs of the agents' runner and whose decisions the models answer, and which tells the events when a run moves on.
func NewRunner(agentRuns *agents.Runner, shells *terminal.Shells, asked *models.Models, feed *events.Feed) *Runner {
	return &Runner{agents: agentRuns, shells: shells, models: asked, events: feed, going: map[string]*going{}}
}

// Returns a project's runs, newest first. One logged as running that is not going went with a brood that stopped, and reads as interrupted.
func (r *Runner) Runs(projectFolder string) ([]Run, error) {
	r.lock.Lock()
	defer r.lock.Unlock()

	runs, err := readRuns(projectFolder)
	for i := range runs {
		if _, isGoing := r.going[runs[i].ID]; runs[i].Outcome == agents.OutcomeRunning && !isGoing {
			interrupt(&runs[i])
		}
	}

	return runs, err
}

// Runs a project's automation now from the trigger that fired, or from all of them when somebody runs it by hand, each step's agent started by startAgent, and returns the run as it was logged. What was opened on GitHub does not come round again, so it is refused as taken while the first agent it would run is busy, rather than started to fail.
func (r *Runner) Run(projectFolder, name string, fired *Firing, startAgent StartAgent) (Run, error) {
	return r.begin(projectFolder, name, fired, nil, startAgent)
}

// Starts a run, which tells ended how it went when it is over.
func (r *Runner) begin(projectFolder, name string, fired *Firing, ended chan Run, startAgent StartAgent) (Run, error) {
	// find an automation that can run, and what its decisions choose among
	automation, err := Read(projectFolder, name)
	if err != nil {
		return Run{}, err
	}
	if automation.Problem != nil {
		return Run{}, errors.New(*automation.Problem)
	}
	known, err := agents.ReadAll(projectFolder)
	if err != nil {
		return Run{}, err
	}
	if busy := r.busyAfter(projectFolder, automation.Nodes, fired); busy != "" {
		return Run{}, failure.Taken("%s is already running", busy)
	}

	// log the run
	run := newRun(automation, fired)
	one := &going{project: projectFolder, run: run, stop: make(chan struct{}, 1), ended: ended}
	one.run.Steps = slices.Clone(run.Steps)
	if err := r.keep(one); err != nil {
		return Run{}, err
	}
	r.tellPages()

	// follow it to its end
	go r.follow(run.ID, plan{nodes: automation.Nodes, decisions: decisionsOf(name, automation.Nodes, known)}, one.stop, startAgent)

	return run, nil
}

// Returns the first agent a firing that saw something would run while that agent is busy, or nothing.
func (r *Runner) busyAfter(projectFolder string, nodes []Node, fired *Firing) string {
	if fired == nil || fired.Subject == nil {
		return ""
	}
	for _, node := range nodes {
		if node.Agent != "" && slices.Contains(node.After, fired.Trigger) && r.agents.IsRunning(projectFolder, node.Agent) {
			return node.Agent
		}
	}

	return ""
}

// Logs a run as it starts and keeps it among those going. An automation runs once at a time in a project, and none starts once brood is stopping.
func (r *Runner) keep(one *going) error {
	r.lock.Lock()
	defer r.lock.Unlock()

	if r.closing {
		return errors.New("brood is stopping")
	}
	for _, other := range r.going {
		if other.project == one.project && other.run.Automation == one.run.Automation {
			return failure.Taken("%s is already running", one.run.Automation)
		}
	}
	if err := writeRun(one.project, one.run); err != nil {
		return err
	}
	r.going[one.run.ID] = one

	return nil
}

// Ends a project's run of an automation: its steps not started are skipped, and the shells of those going are ended.
func (r *Runner) Stop(projectFolder, name string) error {
	r.lock.Lock()
	defer r.lock.Unlock()

	for _, one := range r.going {
		if one.project == projectFolder && one.run.Automation == name {
			select {
			case one.stop <- struct{}{}:
			default: // it has been told already
			}
			return nil
		}
	}

	return failure.NotFound("%s is not running", name)
}

// Follows a project's runs to its new folder, where they are logged as they move on.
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

	for id, one := range r.going {
		if one.project == projectFolder {
			if one.ended != nil {
				close(one.ended)
			}
			delete(r.going, id)
		}
	}
}

// Lets no step start from now on, since brood is stopping and its shells are about to be ended.
func (r *Runner) Close() {
	r.lock.Lock()
	defer r.lock.Unlock()

	r.closing = true
}

// Tells every page the automations' runs changed.
func (r *Runner) tellPages() {
	r.events.Publish(events.Event{Type: events.KindAutomations})
}
