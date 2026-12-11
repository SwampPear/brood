package procedure_test

import (
	. "github.com/SwampPear/brood/backend/internal/procedure"

	"errors"
	"slices"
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
func (fake *fakeShells) end(t *testing.T, name string, code int) {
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

// write saves a procedure and an automation for each of its steps but one named missing.
func write(t *testing.T, project string, procedure Procedure) {
	t.Helper()
	for _, node := range procedure.Nodes {
		if node.Automation != "" && node.Automation != "missing" {
			automation.Write(project, automation.Automation{Name: node.Automation, Agent: "claude", Instructions: "do " + node.Automation})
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
		{Name: "go", Trigger: &automation.Trigger{Kind: automation.ManualKind}},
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
		{Name: "hourly", Trigger: &automation.Trigger{Kind: "every", Config: "1h"}},
		{Name: "by hand", Trigger: &automation.Trigger{Kind: automation.ManualKind}},
		step("on the hour", "hourly"),
		step("when asked", "by hand"),
	}})
	watch := fake.runner.WatchOf(func() (string, string, bool) { return "p", project, true }, func(err error) { t.Error(err) })
	automation.CheckClock(watch, time.Now())
	if names := fake.names(); !slices.Equal(names, []string{"on the hour"}) {
		t.Fatalf("launched %v", names)
	}
	run := latestOf(t, runner, project)
	if outcomes := outcomesOf(run); run.Event.Kind != "every" || outcomes["by hand"] != Skipped || outcomes["when asked"] != Skipped || outcomes["hourly"] != automation.Ended {
		t.Errorf("the run was %+v with %v", run.Event, outcomes)
	}
	automation.CheckClock(watch, time.Now().Add(2*time.Hour))
	if names := fake.names(); len(names) != 1 {
		t.Errorf("the clock started a procedure still running: %v", names)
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
