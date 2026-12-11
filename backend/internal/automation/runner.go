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
	"strings"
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

// TimeLimit is how long a run goes before brood ends it.
const TimeLimit = time.Hour

// IdleLimit is how long a run's agent sits idle, once it has worked, before brood takes it to be done and ends the run: an interactive agent waits for more rather than exiting.
const IdleLimit = 5 * time.Minute

// NoteLimit is the most bytes a hand-off note holds: the steps after it are handed every note before them in one environment variable, which the system caps.
const NoteLimit = 8 * 1024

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
	Event      Event      `json:"event"`
	Agent      string     `json:"agent"`
	Model      string     `json:"model,omitempty"`
	StartedAt  time.Time  `json:"startedAt"`
	EndedAt    *time.Time `json:"endedAt"`
	Outcome    Outcome    `json:"outcome"`
	Error      string     `json:"error,omitempty"`
	// Note is what the agent handed off as it ended the run.
	Note string `json:"note,omitempty"`
	// Chose is the options the agent said continue as it handed off.
	Chose []string `json:"chose,omitempty"`
}

// HandingOff is what a run's agent says as it ends the run.
type HandingOff struct {
	Note   string
	Failed bool
	// Next is the options that continue, for a run whose event gave it options.
	Next []string
}

// Launch opens an automation's agent in a shell of the named project under the session given, handed the automation's instructions and the event that started it.
type Launch func(project, session string, automation Automation, event Event) error

type Hooks struct {
	Launch Launch
	Finish func(session string) bool
	// Changed is told whenever a project's runs change, for the page to read them again.
	Changed func()
	// Now is the clock, time.Now when nil.
	Now func() time.Time
	// Failed is told what went wrong where no caller is waiting to be answered, such as logging a run's end.
	Failed func(err error)
}

// Told is what whoever started a run hears of it.
type Told struct {
	// Asked is told the question the run's agent asks the person. A run started with none has nobody to ask.
	Asked func(question string)
	// Ended is told the run as it ended, once it has been logged.
	Ended func(Run)
}

type inFlight struct {
	projectDir string
	// run is the run as it started, which the outcome is put on as it ends.
	run   Run
	told  Told
	limit *time.Timer
	// limitLeft is how much of the time limit was left at limitFrom, when its clock last started.
	limitLeft time.Duration
	limitFrom time.Time
	idle      *time.Timer
	state     terminal.State
	// asking is a run whose agent waits on the person's answer, with its clocks stopped until it comes.
	asking   bool
	worked   bool
	timedOut bool
	exitCode int
	// handedOff is a run its agent ended with a note, and saidFailed one it said it could not do.
	handedOff  bool
	note       string
	saidFailed bool
	chose      []string
	// finished is a run somebody ended, as stopping it does, so an agent given options is not held to have left them unchosen.
	finished bool
}

type Runner struct {
	hooks     Hooks
	timeLimit time.Duration
	idleLimit time.Duration

	mutex   sync.Mutex
	running map[string]*inFlight
	// armings are what else triggers start, beside automations.
	armings []Arming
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
func (runner *Runner) updateRun(projectDir, session string, change func(run *Run)) error {
	runs, err := readRuns(projectDir)
	if err != nil {
		return fmt.Errorf("logging run %s: %w", session, err)
	}
	index := slices.IndexFunc(runs, func(run Run) bool { return run.Session == session })
	if index < 0 {
		return fmt.Errorf("logging run %s: it is no longer in the log", session)
	}
	change(&runs[index])
	if err := writeRuns(projectDir, runs); err != nil {
		return fmt.Errorf("logging run %s: %w", session, err)
	}
	runner.changed()
	return nil
}

func (runner *Runner) failed(err error) {
	if err != nil && runner.hooks.Failed != nil {
		runner.hooks.Failed(err)
	}
}

// Run starts an automation now. The run is logged and followed before its shell starts, so nothing the shell does is missed, and the launch itself, which can be slow, runs without the mutex, so the states of every other shell are not held up. A failed launch is logged as well as answered, so a triggered one that fails shows on the page and waits for its trigger to fire again.
func (runner *Runner) Run(project, projectDir, name string, event Event) (Run, error) {
	return runner.RunThen(project, projectDir, name, event, Told{})
}

// RunThen runs an automation as Run does, and tells whoever started it what its agent asks and the run once it has ended; a launch that fails is answered and not told.
func (runner *Runner) RunThen(project, projectDir, name string, event Event, told Told) (Run, error) {
	automation, run, err := runner.begin(projectDir, name, event, told)
	if err != nil {
		return Run{}, err
	}
	return runner.launch(project, projectDir, automation, run)
}

func (runner *Runner) launch(project, projectDir string, automation Automation, run Run) (Run, error) {
	err := runner.hooks.Launch(project, run.Session, automation, run.Event)
	if err == nil {
		return run, nil
	}
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	if one := runner.running[run.Session]; one != nil {
		delete(runner.running, run.Session)
		one.limit.Stop()
	}
	ended := runner.now()
	run.EndedAt, run.Outcome, run.Error = &ended, Failed, err.Error()
	return run, errors.Join(err, runner.updateRun(projectDir, run.Session, func(logged *Run) { *logged = run }))
}

// follow starts following a run before its shell starts. Called with the mutex held.
func (runner *Runner) follow(projectDir string, automation Automation, event Event, told Told) Run {
	session := "automation-" + rand.Text()
	run := Run{Automation: automation.Name, Session: session, Event: event, Agent: automation.Agent, Model: automation.Model, StartedAt: runner.now(), Outcome: Running}
	runner.running[session] = &inFlight{projectDir: projectDir, run: run, told: told, limit: runner.limit(session, runner.timeLimit), limitLeft: runner.timeLimit, limitFrom: run.StartedAt}
	return run
}

func (runner *Runner) limit(session string, left time.Duration) *time.Timer {
	return time.AfterFunc(left, func() { runner.end(session, true) })
}

// begin reads the automation under the mutex, so a rename cannot slip between the read and the run it logs.
func (runner *Runner) begin(projectDir, name string, event Event, told Told) (Automation, Run, error) {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	automation, err := Read(projectDir, name)
	if err != nil {
		return Automation{}, Run{}, err
	}
	if automation.Problem != "" {
		return Automation{}, Run{}, apperr.Invalidf("%s", automation.Problem)
	}
	runs, err := runner.runsOf(projectDir)
	if err != nil {
		return Automation{}, Run{}, err
	}
	if slices.ContainsFunc(runs, func(run Run) bool { return run.Automation == automation.Name && run.Outcome == Running }) {
		return Automation{}, Run{}, apperr.Takenf("%s is already running.", automation.Name)
	}
	run := runner.follow(projectDir, automation, event, told)
	if err := writeRuns(projectDir, append([]Run{run}, runs...)); err != nil {
		delete(runner.running, run.Session)
		return Automation{}, Run{}, err
	}
	runner.changed()
	return automation, run, nil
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

// StateChanged follows a run's shell: it ends with its shell, and once its agent has worked and then sat idle past the idle limit. An agent whose terminal calls for the person is left for the time limit, so they can answer it.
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
	one.state, one.worked = state, one.worked || state == terminal.Working
	runner.rest(session, one)
}

// rest starts the idle clock of a run whose agent has worked and now sits idle, unless it waits on the person's answer. Called with the mutex held.
func (runner *Runner) rest(session string, one *inFlight) {
	if one.idle != nil {
		one.idle.Stop()
		one.idle = nil
	}
	if one.state == terminal.Idle && one.worked && !one.asking {
		one.idle = time.AfterFunc(runner.idleLimit, func() { runner.end(session, false) })
	}
}

// Ask has a run wait on the person's answer to its agent's question, which whoever started the run is told. Both clocks stop until Answered, since the person may be long in answering.
func (runner *Runner) Ask(session, question string) error {
	question = strings.TrimSpace(question)
	if question == "" {
		return apperr.Invalidf("Say in question what you need the person to decide.")
	}
	if len(question) > NoteLimit {
		return apperr.Invalidf("A question is at most %d bytes and this one is %d: write the rest to a file and name it in the question.", NoteLimit, len(question))
	}
	runner.mutex.Lock()
	one := runner.running[session]
	var err error
	switch {
	case one == nil || one.told.Asked == nil:
		err = apperr.NotFoundf("No procedure started you, so the person has no inbox to hear you in: do the work with what you have.")
	case one.asking:
		err = apperr.Takenf("Your last question still waits on the person: stop until their answer comes.")
	default:
		one.asking = true
		one.limit.Stop()
		one.limitLeft -= runner.now().Sub(one.limitFrom)
		runner.rest(session, one)
	}
	runner.mutex.Unlock()
	if err != nil {
		return err
	}
	// Not under the mutex: whoever is told logs the question, which may take a while.
	one.told.Asked(question)
	return nil
}

// Answered starts the clocks of a run that waited on the person again, from where they stopped; a run that asked nothing is passed over.
func (runner *Runner) Answered(session string) {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	one := runner.running[session]
	if one == nil || !one.asking {
		return
	}
	one.asking, one.limitFrom = false, runner.now()
	one.limit = runner.limit(session, one.limitLeft)
	runner.rest(session, one)
}

// HandOff ends a run on its agent's word, with the note it hands to whatever comes next; an agent that says it failed fails the run, and one given options says which of them continue. The shell is ended once this has answered, so the agent hears that it was taken.
func (runner *Runner) HandOff(session string, said HandingOff) error {
	note := strings.TrimSpace(said.Note)
	if note == "" {
		return apperr.Invalidf("Say in note what you did and what whoever comes next needs.")
	}
	if len(note) > NoteLimit {
		return apperr.Invalidf("A note is at most %d bytes and this one is %d: write the rest to a file and name it in the note.", NoteLimit, len(note))
	}
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	one := runner.running[session]
	if one == nil {
		return apperr.NotFoundf("No automation started you, so there is nothing to hand off.")
	}
	if one.handedOff {
		return apperr.Takenf("You have handed off already, and brood is closing this terminal.")
	}
	chose, err := chosenOf(one.run.Event.Options, said)
	if err != nil {
		return err
	}
	one.handedOff, one.note, one.saidFailed, one.chose = true, note, said.Failed, chose
	go runner.end(session, false)
	return nil
}

// chosenOf is the options a hand-off says continue, in the order the event gave them: a run given options names some, all or none of them in next unless it failed, and a run given none names nothing.
func chosenOf(options []Option, said HandingOff) ([]string, error) {
	if len(options) == 0 {
		if len(said.Next) > 0 {
			return nil, apperr.Invalidf("You were given no steps to choose among, so leave next out.")
		}
		return nil, nil
	}
	if said.Failed {
		return nil, nil
	}
	steps := make([]string, len(options))
	for index, option := range options {
		steps[index] = option.Step
	}
	offered := "Your options are " + strings.Join(steps, ", ") + "."
	if said.Next == nil {
		return nil, apperr.Invalidf("Say in next which steps continue, as a list of any of your options, or an empty list for none. %s", offered)
	}
	for _, step := range said.Next {
		if !slices.Contains(steps, step) {
			return nil, apperr.Invalidf("%q is not one of your options. %s", step, offered)
		}
	}
	chose := []string{}
	for _, step := range steps {
		if slices.Contains(said.Next, step) {
			chose = append(chose, step)
		}
	}
	return chose, nil
}

// Finish ends a run's shell on somebody's word, as closing its terminal does.
func (runner *Runner) Finish(session string) {
	runner.mutex.Lock()
	if one := runner.running[session]; one != nil {
		one.finished = true
	}
	runner.mutex.Unlock()
	runner.end(session, false)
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
	ended, onEnd := runner.endRun(session)
	// Not under the mutex: what onEnd does next may start another run.
	if onEnd != nil {
		onEnd(ended)
	}
}

func (runner *Runner) endRun(session string) (Run, func(Run)) {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	one := runner.running[session]
	if one == nil {
		return Run{}, nil
	}
	delete(runner.running, session)
	one.limit.Stop()
	if one.idle != nil {
		one.idle.Stop()
	}
	ended := runner.now()
	finish := func(run *Run) {
		run.EndedAt, run.Outcome, run.Note, run.Chose = &ended, Ended, one.note, one.chose
		switch {
		case runner.stopping:
			run.Outcome = Interrupted
		case one.timedOut:
			run.Outcome = TimedOut
		case one.saidFailed:
			run.Outcome, run.Error = Failed, "Its agent said it could not do the work."
		case one.handedOff:
		case one.exitCode != 0:
			run.Outcome, run.Error = Failed, fmt.Sprintf("The agent exited with status %d.", one.exitCode)
		case len(run.Event.Options) > 0 && !one.finished:
			run.Outcome, run.Error = Failed, "Its agent ended without choosing which steps continue."
		}
	}
	finish(&one.run)
	runner.failed(runner.updateRun(one.projectDir, session, finish))
	return one.run, one.told.Ended
}

func (runner *Runner) changed() {
	if runner.hooks.Changed != nil {
		runner.hooks.Changed()
	}
}

// Rename moves an automation's file to a new name and files its past runs under that name, refusing while it runs, since a run in flight is logged under the name it started with.
func (runner *Runner) Rename(projectDir, from, to string) error {
	runner.mutex.Lock()
	defer runner.mutex.Unlock()
	fromFile, err := fileOf(projectDir, from)
	if err != nil {
		return err
	}
	toFile, err := fileOf(projectDir, to)
	if err != nil || from == to {
		return err
	}
	fromInfo, err := os.Stat(fromFile)
	if errors.Is(err, fs.ErrNotExist) {
		return apperr.NotFoundf("There is no automation named %s.", from)
	}
	if err != nil {
		return err
	}
	// On a disk that ignores case, a new name that differs only in case is the same file.
	if toInfo, err := os.Stat(toFile); err == nil && !os.SameFile(fromInfo, toInfo) {
		return apperr.Takenf("%s is taken.", to)
	}
	runs, err := runner.runsOf(projectDir)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(runs, func(run Run) bool { return run.Automation == from && run.Outcome == Running }) {
		return apperr.Takenf("%s is running: rename it once its run ends.", from)
	}
	logged, err := readRuns(projectDir)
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
	// The file goes back to its name if its runs cannot follow it, so the two never disagree.
	if err := writeRuns(projectDir, logged); err != nil {
		return errors.Join(err, os.Rename(toFile, fromFile))
	}
	runner.changed()
	return nil
}
