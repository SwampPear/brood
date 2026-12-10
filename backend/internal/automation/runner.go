package automation

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/terminal"
)

// runsFile is where a project keeps its runs, beside the worktrees brood keeps for it.
const runsFile = ".brood/automations/runs.json"

// keptRuns is how many runs a project's log keeps, newest first.
const keptRuns = 200

// CheckEvery is how often the schedule looks for automations that are due.
const CheckEvery = time.Minute

// dueSlack lets a run start on the check nearest its time: a run's start is stamped a moment after the check that started it, so held to its interval exactly, the next would wait a whole further check.
const dueSlack = CheckEvery / 2

// TimeLimit is how long a run goes before brood ends it.
const TimeLimit = time.Hour

// IdleLimit is how long a run's agent sits idle, once it has worked, before brood takes it to be done and ends the run: an interactive agent waits for more rather than exiting.
const IdleLimit = 5 * time.Minute

type Trigger string

const (
	Manual   Trigger = "manual"
	Schedule Trigger = "schedule"
)

type Outcome string

const (
	Running  Outcome = "running"
	Ended    Outcome = "ended"
	TimedOut Outcome = "timed out"
	Failed   Outcome = "failed"
	// Interrupted is a run whose shell went with a server that stopped before it ended.
	Interrupted Outcome = "interrupted"
)

type Run struct {
	Automation string     `json:"automation"`
	Session    string     `json:"session"`
	Trigger    Trigger    `json:"trigger"`
	Agent      string     `json:"agent"`
	StartedAt  time.Time  `json:"startedAt"`
	EndedAt    *time.Time `json:"endedAt"`
	Outcome    Outcome    `json:"outcome"`
	Error      string     `json:"error,omitempty"`
}

// Launch opens an automation's agent in a shell of the named project under the session given, handed the automation's instructions.
type Launch func(project, session string, automation Automation) error

type Hooks struct {
	Launch Launch
	Finish func(session string) bool
	// Changed is told whenever a project's runs change, for the page to read them again.
	Changed func()
	// Now is the clock, time.Now when nil.
	Now func() time.Time
}

type inFlight struct {
	projectDir string
	limit      *time.Timer
	idle       *time.Timer
	worked     bool
	timedOut   bool
	exitCode   int
}

type Runner struct {
	hooks     Hooks
	timeLimit time.Duration
	idleLimit time.Duration

	mutex   sync.Mutex
	running map[string]*inFlight
	// stopping is a server on its way down, whose shells end with it: their runs are interrupted rather than ended.
	stopping bool
}

func NewRunner(hooks Hooks, timeLimit, idleLimit time.Duration) *Runner {
	if hooks.Now == nil {
		hooks.Now = time.Now
	}
	return &Runner{hooks: hooks, timeLimit: timeLimit, idleLimit: idleLimit, running: map[string]*inFlight{}}
}

func (runner *Runner) now() time.Time { return runner.hooks.Now() }

func readRuns(projectDir string) ([]Run, error) {
	body, err := os.ReadFile(filepath.Join(projectDir, runsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return []Run{}, nil
	}
	if err != nil {
		return nil, err
	}
	runs := []Run{}
	if err := json.Unmarshal(body, &runs); err != nil {
		return nil, err
	}
	return runs, nil
}

func writeRuns(projectDir string, runs []Run) error {
	file := filepath.Join(projectDir, runsFile)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return config.WriteJSON(file, runs[:min(len(runs), keptRuns)])
}

// Runs is a project's runs, newest first. A run left running by a server that has since stopped is told as interrupted.
func (runner *Runner) Runs(projectDir string) ([]Run, error) {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	return runner.runsOf(projectDir)
}

func (runner *Runner) runsOf(projectDir string) ([]Run, error) {
	runs, err := readRuns(projectDir)
	for index, run := range runs {
		if run.Outcome == Running && runner.running[run.Session] == nil {
			runs[index].Outcome = Interrupted
		}
	}
	return runs, err
}

// updateRun rewrites one run of a project's log. Called with the mutex held.
func (runner *Runner) updateRun(projectDir, session string, change func(run *Run)) {
	runs, err := readRuns(projectDir)
	if err != nil {
		return
	}
	index := slices.IndexFunc(runs, func(run Run) bool { return run.Session == session })
	if index < 0 {
		return
	}
	change(&runs[index])
	if writeRuns(projectDir, runs) == nil {
		runner.changed()
	}
}

// Run starts an automation now. The run is logged and followed before its shell starts, so nothing the shell does is missed, and the launch itself, which can be slow, runs without the mutex, so the states of every other shell are not held up. A failed launch is logged as well as answered, so a scheduled one that fails shows on the page and waits its interval before it is tried again.
func (runner *Runner) Run(project, projectDir, name string, trigger Trigger) (Run, error) {
	automation, err := Read(projectDir, name)
	if err != nil {
		return Run{}, err
	}
	if automation.Problem != "" {
		return Run{}, apperr.Invalidf("%s", automation.Problem)
	}
	run, err := runner.begin(projectDir, automation, trigger)
	if err != nil {
		return Run{}, err
	}
	if err := runner.hooks.Launch(project, run.Session, automation); err != nil {
		runner.mutex.Lock()
		defer runner.mutex.Unlock()
		if one := runner.running[run.Session]; one != nil {
			delete(runner.running, run.Session)
			one.limit.Stop()
		}
		ended := runner.now()
		run.EndedAt, run.Outcome, run.Error = &ended, Failed, err.Error()
		runner.updateRun(projectDir, run.Session, func(logged *Run) { *logged = run })
		return run, err
	}
	return run, nil
}

func (runner *Runner) begin(projectDir string, automation Automation, trigger Trigger) (Run, error) {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	runs, err := runner.runsOf(projectDir)
	if err != nil {
		return Run{}, err
	}
	if slices.ContainsFunc(runs, func(run Run) bool { return run.Automation == automation.Name && run.Outcome == Running }) {
		return Run{}, apperr.Takenf("%s is already running.", automation.Name)
	}
	session := "automation-" + rand.Text()
	run := Run{Automation: automation.Name, Session: session, Trigger: trigger, Agent: automation.Agent, StartedAt: runner.now(), Outcome: Running}
	if err := writeRuns(projectDir, append([]Run{run}, runs...)); err != nil {
		return Run{}, err
	}
	runner.running[session] = &inFlight{projectDir: projectDir, limit: time.AfterFunc(runner.timeLimit, func() { runner.end(session, true) })}
	runner.changed()
	return run, nil
}

// Exited is told the code a shell exited with, before it is told the shell is gone.
func (runner *Runner) Exited(session string, code int) {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	if one := runner.running[session]; one != nil {
		one.exitCode = code
	}
}

// Stop is called as the server stops, before it ends the shells, so the runs still going are logged as interrupted.
func (runner *Runner) Stop() {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	runner.stopping = true
}

// StateChanged follows a run's shell: it ends with its shell, and once its agent has worked and then sat idle past the idle limit. An agent waiting on the person is left for the time limit, so they can answer it.
func (runner *Runner) StateChanged(session string, state terminal.State) {
	if state == terminal.Gone {
		runner.Ended(session)
		return
	}
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	one := runner.running[session]
	if one == nil {
		return
	}
	if one.idle != nil {
		one.idle.Stop()
		one.idle = nil
	}
	one.worked = one.worked || state == terminal.Working
	if state == terminal.Idle && one.worked {
		one.idle = time.AfterFunc(runner.idleLimit, func() { runner.end(session, false) })
	}
}

func (runner *Runner) end(session string, timedOut bool) {
	runner.mutex.Lock()
	one := runner.running[session]
	if one != nil {
		one.timedOut = timedOut
	}
	runner.mutex.Unlock()
	// Not under the mutex: finishing a shell tells Ended, which takes it.
	if one != nil && !runner.hooks.Finish(session) {
		runner.Ended(session)
	}
}

// Ended records the end of a run's shell; a session that is no run is passed over. An agent that exits with an error, one that could not start among them, fails its run.
func (runner *Runner) Ended(session string) {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	one := runner.running[session]
	if one == nil {
		return
	}
	delete(runner.running, session)
	one.limit.Stop()
	if one.idle != nil {
		one.idle.Stop()
	}
	ended := runner.now()
	runner.updateRun(one.projectDir, session, func(run *Run) {
		run.EndedAt, run.Outcome = &ended, Ended
		switch {
		case runner.stopping:
			run.Outcome = Interrupted
		case one.timedOut:
			run.Outcome = TimedOut
		case one.exitCode != 0:
			run.Outcome, run.Error = Failed, fmt.Sprintf("The agent exited with status %d.", one.exitCode)
		}
	})
}

func (runner *Runner) changed() {
	if runner.hooks.Changed != nil {
		runner.hooks.Changed()
	}
}

// RunDue starts each active automation of a project whose interval has passed since its last run. Runs missed while brood was not running are not made up: one that is overdue runs once.
func (runner *Runner) RunDue(project, projectDir string) error {
	automations, err := List(projectDir)
	if err != nil {
		return err
	}
	runs, err := runner.Runs(projectDir)
	if err != nil {
		return err
	}
	failures := []error{}
	for _, automation := range automations {
		if !runner.isDue(automation, runs) {
			continue
		}
		if _, err := runner.Run(project, projectDir, automation.Name, Schedule); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

func (runner *Runner) isDue(automation Automation, runs []Run) bool {
	interval, err := Interval(automation.Every)
	if !automation.Active || automation.Problem != "" || err != nil || interval == 0 {
		return false
	}
	last := slices.IndexFunc(runs, func(run Run) bool { return run.Automation == automation.Name })
	return last < 0 || (runs[last].Outcome != Running && runner.now().Sub(runs[last].StartedAt) >= interval-dueSlack)
}

// StartScheduling runs what is due in the open project once each tick, and stops when the answer is called.
func (runner *Runner) StartScheduling(every time.Duration, openProject func() (name, dir string, open bool), failed func(err error)) (stop func()) {
	done := make(chan struct{})
	var ticking sync.WaitGroup
	ticking.Go(func() {
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				if name, dir, open := openProject(); open {
					if err := runner.RunDue(name, dir); err != nil {
						failed(err)
					}
				}
			}
		}
	})
	return func() {
		close(done)
		ticking.Wait()
	}
}
