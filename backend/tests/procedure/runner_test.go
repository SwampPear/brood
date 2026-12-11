package procedure_test

import (
	. "github.com/SwampPear/brood/backend/internal/procedure"

	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SwampPear/brood/backend/internal/automation"
)

type launched struct {
	name    string
	session string
	event   automation.Event
}

type fakeShells struct {
	mutex    sync.Mutex
	launched []launched
	failFor  string
	runner   *automation.Runner
}

func (fake *fakeShells) launch(_, session string, chosen automation.Automation, event automation.Event) error {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if chosen.Name == fake.failFor {
		return errors.New("no folder")
	}
	fake.launched = append(fake.launched, launched{name: chosen.Name, session: session, event: event})
	return nil
}

func (fake *fakeShells) finish(session string) bool {
	go fake.runner.Ended(session)
	return true
}

// end has the shell of the step named exit with the code given.
func (fake *fakeShells) end(t testing.TB, name string, code int) {
	t.Helper()
	fake.mutex.Lock()
	index := slices.IndexFunc(fake.launched, func(one launched) bool { return one.name == name })
	session := ""
	if index >= 0 {
		session = fake.launched[index].session
	}
	fake.mutex.Unlock()
	if index < 0 {
		t.Fatalf("%s was never launched: %v", name, fake.names())
	}
	fake.runner.Exited(session, code)
	fake.runner.Ended(session)
}

func (fake *fakeShells) names() []string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	names := []string{}
	for _, one := range fake.launched {
		names = append(names, one.name)
	}
	return names
}

func newRunner(t *testing.T) (*Runner, *fakeShells, string) {
	t.Helper()
	fake := &fakeShells{}
	fake.runner = automation.NewRunner(automation.Hooks{Launch: fake.launch, Finish: fake.finish}, time.Hour, time.Hour)
	return NewRunner(fake.runner, nil, func(err error) { t.Error(err) }, nil), fake, t.TempDir()
}

type clock struct {
	mutex sync.Mutex
	at    time.Time
}

func (clock *clock) now() time.Time {
	clock.mutex.Lock()
	defer clock.mutex.Unlock()
	return clock.at
}

func (clock *clock) pass(by time.Duration) {
	clock.mutex.Lock()
	defer clock.mutex.Unlock()
	clock.at = clock.at.Add(by)
}

func newClockedRunner(t testing.TB) (*Runner, *fakeShells, string, *clock) {
	t.Helper()
	fake, at := &fakeShells{}, &clock{at: time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)}
	fake.runner = automation.NewRunner(automation.Hooks{Launch: fake.launch, Finish: fake.finish, Now: at.now}, time.Hour, time.Hour)
	return NewRunner(fake.runner, nil, func(err error) { t.Error(err) }, at.now), fake, t.TempDir(), at
}

func watchOf(t testing.TB, runner *Runner, project string) Watch {
	t.Helper()
	return runner.WatchOf(func() (string, string, bool) { return "p", project, true }, func(err error) { t.Error(err) })
}

func hourly(name string, active bool) Procedure {
	return Procedure{Name: name, Active: active, Nodes: []Node{{Name: "hourly", Trigger: &Trigger{Kind: "every", Config: "1h"}}, step(name, "hourly")}}
}

// write saves a procedure and an automation for each of its steps but one named missing.
func write(t testing.TB, project string, procedure Procedure) {
	t.Helper()
	for _, node := range procedure.Nodes {
		if node.Automation != "" && node.Automation != "missing" {
			automation.Write(project, automation.Automation{Name: node.Automation, TerminalAgent: "claude", Instructions: "do " + node.Automation})
		}
	}
	if _, err := Write(project, procedure); err != nil {
		t.Fatal(err)
	}
}

func step(name string, after ...string) Node {
	return Node{Name: name, After: after, Automation: name}
}

func latestOf(t *testing.T, runner *Runner, project string) Run {
	t.Helper()
	runs, err := runner.Runs(project)
	if err != nil || len(runs) == 0 {
		t.Fatalf("runs %+v, %v", runs, err)
	}
	return runs[0]
}

func outcomesOf(run Run) map[string]automation.Outcome {
	outcomes := map[string]automation.Outcome{}
	for _, step := range run.Steps {
		outcomes[step.Node] = step.Outcome
	}
	return outcomes
}

func TestAStepStartsOnceEveryNodeItComesAfterHasEndedAndBranchesRunTogether(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Procedure{Name: "p", Nodes: []Node{
		{Name: "go", Trigger: &Trigger{Kind: automation.ManualKind}},
		step("left", "go"),
		step("right", "go"),
		step("join", "left", "right"),
	}})
	if _, err := runner.Run("p", project, "p", automation.ManualEvent, nil); err != nil {
		t.Fatal(err)
	}
	if names := fake.names(); !slices.Equal(names, []string{"left", "right"}) {
		t.Fatalf("launched %v", names)
	}
	if _, err := runner.Run("p", project, "p", automation.ManualEvent, nil); err == nil {
		t.Error("a second run started while the first was running")
	}
	fake.end(t, "left", 0)
	if names := fake.names(); len(names) != 2 {
		t.Fatalf("join started before right ended: %v", names)
	}
	fake.end(t, "right", 0)
	if names := fake.names(); !slices.Equal(names, []string{"left", "right", "join"}) {
		t.Fatalf("launched %v", names)
	}
	if event := fake.launched[2].event; event.Kind != "procedure" || event.Subject != "procedure p, step join, after left, right, each ended" {
		t.Errorf("join was started by %+v", event)
	}
	fake.end(t, "join", 0)
	run := latestOf(t, runner, project)
	if run.Outcome != automation.Ended || run.EndedAt == nil {
		t.Errorf("the run ended as %+v", run)
	}
	for node, outcome := range outcomesOf(run) {
		if outcome != automation.Ended {
			t.Errorf("%s %s", node, outcome)
		}
	}
}

func TestAFailedStepStopsEverythingAfterItButNotAnIndependentBranch(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Procedure{Name: "p", Nodes: []Node{
		step("broken"),
		step("after broken", "broken"),
		step("further", "after broken"),
		step("apart"),
	}})
	runner.Run("p", project, "p", automation.ManualEvent, nil)
	fake.end(t, "broken", 1)
	fake.end(t, "apart", 0)
	run := latestOf(t, runner, project)
	want := map[string]automation.Outcome{"broken": automation.Failed, "after broken": Skipped, "further": Skipped, "apart": automation.Ended}
	if outcomes := outcomesOf(run); run.Outcome != automation.Failed || !mapsEqual(outcomes, want) {
		t.Errorf("the run is %s with %v", run.Outcome, outcomes)
	}
}

func TestStoppingARunSkipsTheStepsNotStartedAndEndsTheShellsOfThoseGoing(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Procedure{Name: "p", Nodes: []Node{step("going"), step("waiting", "going")}})
	runner.Run("p", project, "p", automation.ManualEvent, nil)
	if err := runner.Stop(project, "p"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for latestOf(t, runner, project).Outcome == automation.Running {
		if time.Now().After(deadline) {
			t.Fatal("the run never ended")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if outcomes := outcomesOf(latestOf(t, runner, project)); outcomes["going"] == automation.Running || outcomes["waiting"] != Skipped {
		t.Errorf("outcomes %v", outcomes)
	}
	if names := fake.names(); !slices.Equal(names, []string{"going"}) {
		t.Errorf("launched %v", names)
	}
	if err := runner.Stop(project, "p"); err == nil {
		t.Error("stopping a procedure that is not running was not refused")
	}
}

func mapsEqual(a, b map[string]automation.Outcome) bool {
	if len(a) != len(b) {
		return false
	}
	for key, value := range a {
		if b[key] != value {
			return false
		}
	}
	return true
}

func TestAStepThatCannotStartFailsAndAnAutomationStepRunsTheAutomationNamed(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Procedure{Name: "p", Nodes: []Node{
		{Name: "saved", Automation: "saved"},
		{Name: "missing", Automation: "missing"},
		step("after missing", "missing"),
	}})
	runner.Run("p", project, "p", automation.ManualEvent, nil)
	if names := fake.names(); !slices.Equal(names, []string{"saved"}) {
		t.Fatalf("launched %v", names)
	}
	fake.end(t, "saved", 0)
	run := latestOf(t, runner, project)
	if outcomes := outcomesOf(run); outcomes["missing"] != automation.Failed || outcomes["after missing"] != Skipped || outcomes["saved"] != automation.Ended {
		t.Errorf("outcomes %v", outcomes)
	}
	if step := run.Steps[1]; step.Error != "There is no automation named missing." {
		t.Errorf("the missing step says %q", step.Error)
	}
	if runs, _ := fake.runner.Runs(project); len(runs) != 1 || runs[0].Automation != "saved" || runs[0].Event.Kind != "procedure" {
		t.Errorf("the automation's own log holds %+v", runs)
	}
}

func TestATriggerThatDidNotFireSkipsTheStepsAfterIt(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Procedure{Name: "p", Active: true, Nodes: []Node{
		{Name: "hourly", Trigger: &Trigger{Kind: "every", Config: "1h"}},
		{Name: "by hand", Trigger: &Trigger{Kind: automation.ManualKind}},
		step("on the hour", "hourly"),
		step("when asked", "by hand"),
	}})
	watch := runner.WatchOf(func() (string, string, bool) { return "p", project, true }, func(err error) { t.Error(err) })
	CheckClock(watch, time.Now())
	if names := fake.names(); !slices.Equal(names, []string{"on the hour"}) {
		t.Fatalf("launched %v", names)
	}
	run := latestOf(t, runner, project)
	if outcomes := outcomesOf(run); run.Event.Kind != "every" || outcomes["by hand"] != Skipped || outcomes["when asked"] != Skipped || outcomes["hourly"] != automation.Ended {
		t.Errorf("the run was %+v with %v", run.Event, outcomes)
	}
	CheckClock(watch, time.Now().Add(2*time.Hour))
	if names := fake.names(); len(names) != 1 {
		t.Errorf("the clock started a procedure still running: %v", names)
	}
}

func TestOnlyActiveProceduresWithAnEveryTriggerRunWhenDue(t *testing.T) {
	runner, fake, project, at := newClockedRunner(t)
	write(t, project, hourly("due", true))
	write(t, project, hourly("inactive", false))
	write(t, project, Procedure{Name: "manual", Active: true, Nodes: []Node{{Name: "by hand", Trigger: &Trigger{Kind: automation.ManualKind}}, step("manual", "by hand")}})
	watch := watchOf(t, runner, project)
	CheckClock(watch, at.now())
	run := latestOf(t, runner, project)
	if run.Event.Kind != "every" || run.Event.Subject != "1h" {
		t.Errorf("the run was logged as started by %+v", run.Event)
	}
	fake.end(t, "due", 0)
	at.pass(59 * time.Minute)
	CheckClock(watch, at.now())
	if names := fake.names(); !slices.Equal(names, []string{"due"}) {
		t.Errorf("launched %v before the hour was up", names)
	}
}

func TestAnEveryTriggerStartsOnTheCheckNearestItsTime(t *testing.T) {
	runner, fake, project, at := newClockedRunner(t)
	write(t, project, hourly("due", true))
	watch := watchOf(t, runner, project)
	CheckClock(watch, at.now())
	fake.end(t, "due", 0)
	at.pass(time.Hour - time.Second)
	CheckClock(watch, at.now())
	if names := fake.names(); len(names) != 2 {
		t.Errorf("launched %v: the second run waited a further check", names)
	}
}

func TestTwoTriggersDueAtOnceStartAProcedureOnceAndPassOverOneStillRunning(t *testing.T) {
	runner, fake, project, at := newClockedRunner(t)
	write(t, project, Procedure{Name: "busy", Active: true, Nodes: []Node{
		{Name: "each minute", Trigger: &Trigger{Kind: "every", Config: "1m"}},
		{Name: "each other minute", Trigger: &Trigger{Kind: "every", Config: "2m"}},
		step("first", "each minute"),
		step("second", "each other minute"),
	}})
	watch := watchOf(t, runner, project)
	CheckClock(watch, at.now())
	at.pass(time.Hour)
	CheckClock(watch, at.now())
	if names := fake.names(); len(names) != 1 {
		t.Errorf("launched %v: two triggers at once, or one over a run still going", names)
	}
}

func TestARunLeftByAServerThatStoppedIsInterruptedWithTheStepsItHadNotFinished(t *testing.T) {
	runner, _, project := newRunner(t)
	write(t, project, Procedure{Name: "p", Nodes: []Node{step("first"), step("second", "first")}})
	runner.Run("p", project, "p", automation.ManualEvent, nil)
	restarted, _, _ := newRunner(t)
	run := latestOf(t, restarted, project)
	if outcomes := outcomesOf(run); run.Outcome != automation.Interrupted || outcomes["first"] != automation.Interrupted || outcomes["second"] != Skipped {
		t.Errorf("the run is %s with %v", run.Outcome, outcomes)
	}
}

func TestRenamingMovesTheFileAndItsRunsButNotWhileItRuns(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Procedure{Name: "a", Nodes: []Node{step("only")}})
	runner.Run("p", project, "a", automation.ManualEvent, nil)
	if err := runner.Rename(project, "a", "b"); err == nil {
		t.Error("renamed a procedure while it ran")
	}
	fake.end(t, "only", 0)
	if err := runner.Rename(project, "a", "b"); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(project, "b"); err != nil {
		t.Error(err)
	}
	if run := latestOf(t, runner, project); run.Procedure != "b" {
		t.Errorf("the run is filed under %s", run.Procedure)
	}
}

func chooser(name string, after ...string) Node {
	return Node{Name: name, After: after, Automation: name, Choose: true}
}

// handOff has the agent of the step named hand off.
func (fake *fakeShells) handOff(t *testing.T, name string, said automation.HandingOff) error {
	t.Helper()
	fake.mutex.Lock()
	index := slices.IndexFunc(fake.launched, func(one launched) bool { return one.name == name })
	session := ""
	if index >= 0 {
		session = fake.launched[index].session
	}
	fake.mutex.Unlock()
	if index < 0 {
		t.Fatalf("%s was never launched: %v", name, fake.names())
	}
	return fake.runner.HandOff(session, said)
}

// settledAs waits for the run to stand as wanted with every running step's shell logged, since a hand-off ends its shell and starts the next steps after it has answered.
func settledAs(t *testing.T, runner *Runner, project string, want map[string]automation.Outcome) Run {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		run := latestOf(t, runner, project)
		started := !slices.ContainsFunc(run.Steps, func(step StepRun) bool { return step.Outcome == automation.Running && step.Session == "" })
		if started && mapsEqual(outcomesOf(run), want) {
			return run
		}
		if time.Now().After(deadline) {
			t.Fatalf("the run is %s with %v, wanted %v", run.Outcome, outcomesOf(run), want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func choosing(t *testing.T) (*Runner, *fakeShells, string) {
	t.Helper()
	runner, fake, project := newRunner(t)
	write(t, project, Procedure{Name: "p", Nodes: []Node{
		chooser("pick"),
		step("a", "pick"),
		step("b", "pick"),
		step("c", "pick"),
		step("join", "a", "b"),
		step("tail", "c"),
	}})
	if _, err := runner.Run("p", project, "p", automation.ManualEvent, nil); err != nil {
		t.Fatal(err)
	}
	return runner, fake, project
}

func TestAChoosingStepStartsOnlyTheStepsItChoseAndAStepAfterOneOfThemStillRuns(t *testing.T) {
	runner, fake, project := choosing(t)
	options := []automation.Option{{Step: "a", Automation: "a"}, {Step: "b", Automation: "b"}, {Step: "c", Automation: "c"}}
	if event := fake.launched[0].event; !slices.Equal(event.Options, options) {
		t.Errorf("pick was given the options %+v", event.Options)
	}
	if err := fake.handOff(t, "pick", automation.HandingOff{Note: "Only a is needed.", Next: []string{"a"}}); err != nil {
		t.Fatal(err)
	}
	settledAs(t, runner, project, map[string]automation.Outcome{"pick": automation.Ended, "a": automation.Running, "b": NotChosen, "c": NotChosen, "join": Pending, "tail": NotChosen})
	if event := fake.launched[1].event; len(event.Options) != 0 || !slices.Equal(event.Handoffs, []automation.Handoff{{Step: "pick", Note: "Only a is needed."}}) {
		t.Errorf("a was started by %+v", event)
	}
	fake.end(t, "a", 0)
	if event := fake.launched[2].event; event.Subject != "procedure p, step join, after a, each ended" {
		t.Errorf("join was started by %+v", event)
	}
	fake.end(t, "join", 0)
	run := latestOf(t, runner, project)
	want := map[string]automation.Outcome{"pick": automation.Ended, "a": automation.Ended, "b": NotChosen, "c": NotChosen, "join": automation.Ended, "tail": NotChosen}
	if outcomes := outcomesOf(run); run.Outcome != automation.Ended || !mapsEqual(outcomes, want) {
		t.Errorf("the run is %s with %v", run.Outcome, outcomes)
	}
	if chose := run.Steps[0].Chose; !slices.Equal(chose, []string{"a"}) {
		t.Errorf("pick is logged as choosing %v", chose)
	}
}

func TestAChoosingStepMayChooseSeveralOrNoneAndAChoiceItWasNotOfferedIsRefused(t *testing.T) {
	runner, fake, project := choosing(t)
	for said, want := range map[*automation.HandingOff]string{
		{Note: "done"}: "Your options are a, b, c.",
		{Note: "done", Next: []string{"a", "join"}}:   `"join" is not one of your options`,
		{Note: "done", Next: []string{"b", "nobody"}}: `"nobody" is not one of your options`,
	} {
		if err := fake.handOff(t, "pick", *said); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%+v was answered %v", *said, err)
		}
	}
	if err := fake.handOff(t, "pick", automation.HandingOff{Note: "done", Next: []string{"c", "a"}}); err != nil {
		t.Fatal(err)
	}
	settledAs(t, runner, project, map[string]automation.Outcome{"pick": automation.Ended, "a": automation.Running, "b": NotChosen, "c": automation.Running, "join": Pending, "tail": Pending})
	if err := fake.handOff(t, "a", automation.HandingOff{Note: "done", Next: []string{"join"}}); err == nil || !strings.Contains(err.Error(), "leave next out") {
		t.Errorf("a step that does not choose named what continues and was answered %v", err)
	}

	runner, fake, project = choosing(t)
	if err := fake.handOff(t, "pick", automation.HandingOff{Note: "Nothing to do.", Next: []string{}}); err != nil {
		t.Fatal(err)
	}
	run := settledAs(t, runner, project, map[string]automation.Outcome{"pick": automation.Ended, "a": NotChosen, "b": NotChosen, "c": NotChosen, "join": NotChosen, "tail": NotChosen})
	if run.Outcome != automation.Ended {
		t.Errorf("the run is %s", run.Outcome)
	}
}

func TestAChoosingStepThatEndsWithoutChoosingOrSaysItFailedSkipsTheStepsAfterIt(t *testing.T) {
	skipped := map[string]automation.Outcome{"pick": automation.Failed, "a": Skipped, "b": Skipped, "c": Skipped, "join": Skipped, "tail": Skipped}

	runner, fake, project := choosing(t)
	fake.end(t, "pick", 0)
	run := latestOf(t, runner, project)
	if outcomes := outcomesOf(run); run.Outcome != automation.Failed || !mapsEqual(outcomes, skipped) || !strings.Contains(run.Steps[0].Error, "without choosing") {
		t.Errorf("the run is %s with %v: %s", run.Outcome, outcomes, run.Steps[0].Error)
	}

	runner, fake, project = choosing(t)
	if err := fake.handOff(t, "pick", automation.HandingOff{Note: "The tracker is down.", Failed: true}); err != nil {
		t.Fatal(err)
	}
	settledAs(t, runner, project, skipped)
}

func TestAStepChosenIsSkippedWhenAnotherStepBeforeItFailsAndAStepSetToChooseWithNothingAfterItHandsOffAsAnyOther(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Procedure{Name: "p", Nodes: []Node{
		chooser("pick"),
		step("broken"),
		step("both", "pick", "broken"),
		chooser("last", "pick"),
	}})
	runner.Run("p", project, "p", automation.ManualEvent, nil)
	if err := fake.handOff(t, "pick", automation.HandingOff{Note: "done", Next: []string{"both", "last"}}); err != nil {
		t.Fatal(err)
	}
	settledAs(t, runner, project, map[string]automation.Outcome{"pick": automation.Ended, "broken": automation.Running, "both": Pending, "last": automation.Running})
	fake.end(t, "broken", 1)
	if err := fake.handOff(t, "last", automation.HandingOff{Note: "done"}); err != nil {
		t.Fatal(err)
	}
	run := settledAs(t, runner, project, map[string]automation.Outcome{"pick": automation.Ended, "broken": automation.Failed, "both": Skipped, "last": automation.Ended})
	if run.Outcome != automation.Failed {
		t.Errorf("the run is %s", run.Outcome)
	}
}

func TestStoppingARunWhileAStepIsChoosingDoesNotHoldItsTerminalAgentToHaveLeftItsOptionsUnchosen(t *testing.T) {
	runner, _, project := choosing(t)
	if err := runner.Stop(project, "p"); err != nil {
		t.Fatal(err)
	}
	run := settledAs(t, runner, project, map[string]automation.Outcome{"pick": automation.Ended, "a": Skipped, "b": Skipped, "c": Skipped, "join": Skipped, "tail": Skipped})
	if run.Steps[0].Error != "" {
		t.Errorf("the stopped step says %q", run.Steps[0].Error)
	}
}

func TestARunStillHeldStartedWhenAFreshReadOfItsFileSaysSoWithNoMonotonicReading(t *testing.T) {
	runner, _, project := newRunner(t)
	write(t, project, Procedure{Name: "ship", Nodes: []Node{{Name: "by hand", Trigger: &Trigger{Kind: automation.ManualKind}}, step("build", "by hand")}})
	if _, err := runner.Run("p", project, "ship", automation.ManualEvent, nil); err != nil {
		t.Fatal(err)
	}
	if held := latestOf(t, runner, project).StartedAt; held != held.Round(0) {
		t.Errorf("held %v", held)
	}
}
