package automation_test

import (
	. "github.com/SwampPear/brood/backend/internal/automation"

	"context"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SwampPear/brood/backend/internal/agent"
)

type launched struct {
	name    string
	session string
	event   agent.Event
}

type decided struct {
	chose []string
	// handed is what a step chosen is handed in place of everything the decision was.
	handed map[string][]agent.Handoff
	err    error
}

type fakeShells struct {
	mutex    sync.Mutex
	launched []launched
	failFor  string
	runner   *agent.Runner
	asked    []Deciding
	answers  map[string]chan decided
}

func (fake *fakeShells) answerOf(step string) chan decided {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if fake.answers == nil {
		fake.answers = map[string]chan decided{}
	}
	if fake.answers[step] == nil {
		fake.answers[step] = make(chan decided, 1)
	}
	return fake.answers[step]
}

// decides has the decision model answer the decision named with the steps the run goes on to, whether it has been asked yet or not.
func (fake *fakeShells) decides(step string, chose ...string) {
	fake.answerOf(step) <- decided{chose: chose}
}

// decidesHanding has the decision model go on to each step named, handed only what is given for it.
func (fake *fakeShells) decidesHanding(step string, handed map[string][]agent.Handoff) {
	fake.answerOf(step) <- decided{chose: slices.Collect(maps.Keys(handed)), handed: handed}
}

func (fake *fakeShells) cannotDecide(step string, err error) {
	fake.answerOf(step) <- decided{err: err}
}

func (fake *fakeShells) askedOf() []Deciding {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return slices.Clone(fake.asked)
}

// decide stands in for the decision model: it keeps what it was asked and waits for the test's answer, or for the run to be stopped.
func (fake *fakeShells) decide(ctx context.Context, deciding Deciding) ([]Chosen, error) {
	fake.mutex.Lock()
	fake.asked = append(fake.asked, deciding)
	fake.mutex.Unlock()
	select {
	case answer := <-fake.answerOf(deciding.Step):
		chose := []Chosen{}
		for _, step := range answer.chose {
			handed, split := answer.handed[step]
			if !split {
				handed = deciding.Handoffs
			}
			chose = append(chose, Chosen{Step: step, Handoffs: handed})
		}
		return chose, answer.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (fake *fakeShells) launch(_, session string, chosen agent.Agent, event agent.Event) error {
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
	fake.runner = agent.NewRunner(agent.Hooks{Launch: fake.launch, Finish: fake.finish}, time.Hour, time.Hour)
	return NewRunner(fake.runner, fake.decide, nil, func(err error) { t.Error(err) }, nil), fake, t.TempDir()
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
	fake.runner = agent.NewRunner(agent.Hooks{Launch: fake.launch, Finish: fake.finish, Now: at.now}, time.Hour, time.Hour)
	return NewRunner(fake.runner, fake.decide, nil, func(err error) { t.Error(err) }, at.now), fake, t.TempDir(), at
}

func watchOf(t testing.TB, runner *Runner, project string) Watch {
	t.Helper()
	return runner.WatchOf(func() (string, string, bool) { return "p", project, true }, func(err error) { t.Error(err) })
}

func hourly(name string, active bool) Automation {
	return Automation{Name: name, Active: active, Nodes: []Node{{Name: "hourly", Trigger: &Trigger{Kind: "every", Config: "1h"}}, step(name, "hourly")}}
}

// write saves an automation and an agent for each of its steps but one named missing.
func write(t testing.TB, project string, automation Automation) {
	t.Helper()
	for _, node := range automation.Nodes {
		if node.Agent != "" && node.Agent != "missing" {
			agent.Write(project, agentOf(node))
		}
	}
	if _, err := Write(project, automation); err != nil {
		t.Fatal(err)
	}
}

func step(name string, after ...string) Node {
	return Node{Name: name, After: after, Agent: name}
}

const decisionAgentPrefix = "decide "

// decision is a step whose agent is a decision, which write and prepare save as one by its name.
func decision(name string, after ...string) Node {
	return Node{Name: name, After: after, Agent: decisionAgentPrefix + name}
}

func isDecision(node Node) bool {
	return strings.HasPrefix(node.Agent, decisionAgentPrefix)
}

func agentOf(node Node) agent.Agent {
	if isDecision(node) {
		return agent.Agent{Name: node.Agent, Type: agent.DecisionType, Instructions: "choose for " + node.Name}
	}
	return agent.Agent{Name: node.Agent, TerminalAgent: "claude", Instructions: "do " + node.Agent}
}

func latestOf(t *testing.T, runner *Runner, project string) Run {
	t.Helper()
	runs, err := runner.Runs(project)
	if err != nil || len(runs) == 0 {
		t.Fatalf("runs %+v, %v", runs, err)
	}
	return runs[0]
}

func outcomesOf(run Run) map[string]agent.Outcome {
	outcomes := map[string]agent.Outcome{}
	for _, step := range run.Steps {
		outcomes[step.Node] = step.Outcome
	}
	return outcomes
}

func TestAStepStartsOnceEveryNodeItComesAfterHasEndedAndBranchesRunTogether(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Automation{Name: "p", Nodes: []Node{
		{Name: "go", Trigger: &Trigger{Kind: agent.ManualKind}},
		decision("split", "go"),
		step("left", "split"),
		step("right", "split"),
		step("join", "left", "right"),
	}})
	fake.decides("split", "left", "right")
	if _, err := runner.Run("p", project, "p", agent.ManualEvent, nil); err != nil {
		t.Fatal(err)
	}
	settledAs(t, runner, project, map[string]agent.Outcome{"go": agent.Ended, "split": agent.Ended, "left": agent.Running, "right": agent.Running, "join": Pending})
	if names := fake.names(); !slices.Equal(names, []string{"left", "right"}) {
		t.Fatalf("launched %v", names)
	}
	if _, err := runner.Run("p", project, "p", agent.ManualEvent, nil); err == nil {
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
	if event := fake.launched[0].event; event.Subject != "automation p, step left, after split, each ended" {
		t.Errorf("left was started by %+v", event)
	}
	if event := fake.launched[2].event; event.Kind != "automation" || event.Subject != "automation p, step join, after left, right, each ended" {
		t.Errorf("join was started by %+v", event)
	}
	fake.end(t, "join", 0)
	run := latestOf(t, runner, project)
	if run.Outcome != agent.Ended || run.EndedAt == nil {
		t.Errorf("the run ended as %+v", run)
	}
	for node, outcome := range outcomesOf(run) {
		if outcome != agent.Ended {
			t.Errorf("%s %s", node, outcome)
		}
	}
}

func TestAFailedStepStopsEverythingAfterItButNotAnIndependentBranch(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Automation{Name: "p", Nodes: []Node{
		step("broken"),
		step("after broken", "broken"),
		step("further", "after broken"),
		step("apart"),
	}})
	runner.Run("p", project, "p", agent.ManualEvent, nil)
	fake.end(t, "broken", 1)
	fake.end(t, "apart", 0)
	run := latestOf(t, runner, project)
	want := map[string]agent.Outcome{"broken": agent.Failed, "after broken": Skipped, "further": Skipped, "apart": agent.Ended}
	if outcomes := outcomesOf(run); run.Outcome != agent.Failed || !mapsEqual(outcomes, want) {
		t.Errorf("the run is %s with %v", run.Outcome, outcomes)
	}
}

func TestStoppingARunSkipsTheStepsNotStartedAndEndsTheShellsOfThoseGoing(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Automation{Name: "p", Nodes: []Node{step("going"), step("waiting", "going")}})
	runner.Run("p", project, "p", agent.ManualEvent, nil)
	if err := runner.Stop(project, "p"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for latestOf(t, runner, project).Outcome == agent.Running {
		if time.Now().After(deadline) {
			t.Fatal("the run never ended")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if outcomes := outcomesOf(latestOf(t, runner, project)); outcomes["going"] == agent.Running || outcomes["waiting"] != Skipped {
		t.Errorf("outcomes %v", outcomes)
	}
	if names := fake.names(); !slices.Equal(names, []string{"going"}) {
		t.Errorf("launched %v", names)
	}
	if err := runner.Stop(project, "p"); err == nil {
		t.Error("stopping an automation that is not running was not refused")
	}
}

func mapsEqual(a, b map[string]agent.Outcome) bool {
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

func TestAStepThatCannotStartFailsAndAnAgentStepRunsTheAgentNamed(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Automation{Name: "p", Nodes: []Node{
		{Name: "saved", Agent: "saved"},
		{Name: "missing", Agent: "missing"},
		step("after missing", "missing"),
	}})
	runner.Run("p", project, "p", agent.ManualEvent, nil)
	if names := fake.names(); !slices.Equal(names, []string{"saved"}) {
		t.Fatalf("launched %v", names)
	}
	fake.end(t, "saved", 0)
	run := latestOf(t, runner, project)
	if outcomes := outcomesOf(run); outcomes["missing"] != agent.Failed || outcomes["after missing"] != Skipped || outcomes["saved"] != agent.Ended {
		t.Errorf("outcomes %v", outcomes)
	}
	if step := run.Steps[1]; step.Error != "There is no agent named missing." {
		t.Errorf("the missing step says %q", step.Error)
	}
	if runs, _ := fake.runner.Runs(project); len(runs) != 1 || runs[0].Agent != "saved" || runs[0].Event.Kind != "automation" {
		t.Errorf("the agent's own log holds %+v", runs)
	}
}

func TestATriggerThatDidNotFireSkipsTheStepsAfterIt(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Automation{Name: "p", Active: true, Nodes: []Node{
		{Name: "hourly", Trigger: &Trigger{Kind: "every", Config: "1h"}},
		{Name: "by hand", Trigger: &Trigger{Kind: agent.ManualKind}},
		step("on the hour", "hourly"),
		step("when asked", "by hand"),
	}})
	watch := runner.WatchOf(func() (string, string, bool) { return "p", project, true }, func(err error) { t.Error(err) })
	CheckClock(watch, time.Now())
	if names := fake.names(); !slices.Equal(names, []string{"on the hour"}) {
		t.Fatalf("launched %v", names)
	}
	run := latestOf(t, runner, project)
	if outcomes := outcomesOf(run); run.Event.Kind != "every" || outcomes["by hand"] != Skipped || outcomes["when asked"] != Skipped || outcomes["hourly"] != agent.Ended {
		t.Errorf("the run was %+v with %v", run.Event, outcomes)
	}
	CheckClock(watch, time.Now().Add(2*time.Hour))
	if names := fake.names(); len(names) != 1 {
		t.Errorf("the clock started an automation still running: %v", names)
	}
}

func TestOnlyActiveAutomationsWithAnEveryTriggerRunWhenDue(t *testing.T) {
	runner, fake, project, at := newClockedRunner(t)
	write(t, project, hourly("due", true))
	write(t, project, hourly("inactive", false))
	write(t, project, Automation{Name: "manual", Active: true, Nodes: []Node{{Name: "by hand", Trigger: &Trigger{Kind: agent.ManualKind}}, step("manual", "by hand")}})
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

func TestTwoTriggersDueAtOnceStartAAutomationOnceAndPassOverOneStillRunning(t *testing.T) {
	runner, fake, project, at := newClockedRunner(t)
	write(t, project, Automation{Name: "busy", Active: true, Nodes: []Node{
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
	write(t, project, Automation{Name: "p", Nodes: []Node{step("first"), step("second", "first")}})
	runner.Run("p", project, "p", agent.ManualEvent, nil)
	restarted, _, _ := newRunner(t)
	run := latestOf(t, restarted, project)
	if outcomes := outcomesOf(run); run.Outcome != agent.Interrupted || outcomes["first"] != agent.Interrupted || outcomes["second"] != Skipped {
		t.Errorf("the run is %s with %v", run.Outcome, outcomes)
	}
}

func TestRenamingMovesTheFileAndItsRunsButNotWhileItRuns(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Automation{Name: "a", Nodes: []Node{step("only")}})
	runner.Run("p", project, "a", agent.ManualEvent, nil)
	if err := runner.Rename(project, "a", "b"); err == nil {
		t.Error("renamed an automation while it ran")
	}
	fake.end(t, "only", 0)
	if err := runner.Rename(project, "a", "b"); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(project, "b"); err != nil {
		t.Error(err)
	}
	if run := latestOf(t, runner, project); run.Automation != "b" {
		t.Errorf("the run is filed under %s", run.Automation)
	}
}

// handOff has the agent of the step named hand off.
func (fake *fakeShells) handOff(t *testing.T, name string, said agent.HandingOff) error {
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
func settledAs(t *testing.T, runner *Runner, project string, want map[string]agent.Outcome) Run {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		run := latestOf(t, runner, project)
		started := !slices.ContainsFunc(run.Steps, func(step StepRun) bool { return step.Outcome == agent.Running && step.Session == "" })
		if started && mapsEqual(outcomesOf(run), want) {
			return run
		}
		if time.Now().After(deadline) {
			t.Fatalf("the run is %s with %v, wanted %v", run.Outcome, outcomesOf(run), want)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// deciding starts a run whose first step has handed off to a decision among three steps, which waits to be answered.
func deciding(t *testing.T) (*Runner, *fakeShells, string) {
	t.Helper()
	runner, fake, project := newRunner(t)
	write(t, project, Automation{Name: "p", Nodes: []Node{
		step("triage"),
		decision("pick", "triage"),
		step("a", "pick"),
		step("b", "pick"),
		step("c", "pick"),
		step("join", "a", "b"),
		step("tail", "c"),
	}})
	if _, err := runner.Run("p", project, "p", agent.ManualEvent, nil); err != nil {
		t.Fatal(err)
	}
	if err := fake.handOff(t, "triage", agent.HandingOff{Note: "Only a is needed."}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for len(fake.askedOf()) == 0 {
		if time.Now().After(deadline) {
			t.Fatalf("pick was never asked: %v", outcomesOf(latestOf(t, runner, project)))
		}
		time.Sleep(5 * time.Millisecond)
	}
	return runner, fake, project
}

func TestADecisionIsAskedOfTheStepsAfterItAndStartsOnlyThoseItChoseHandedWhatItWasHanded(t *testing.T) {
	runner, fake, project := deciding(t)
	fake.decides("pick", "a")
	settledAs(t, runner, project, map[string]agent.Outcome{"triage": agent.Ended, "pick": agent.Ended, "a": agent.Running, "b": NotChosen, "c": NotChosen, "join": Pending, "tail": NotChosen})
	want := Deciding{
		Automation:   "p",
		Step:         "pick",
		Instructions: "choose for pick",
		Handoffs:     []agent.Handoff{{Step: "triage", Note: "Only a is needed."}},
		Options:      []Option{{Step: "a", Agent: "a", Instructions: "do a"}, {Step: "b", Agent: "b", Instructions: "do b"}, {Step: "c", Agent: "c", Instructions: "do c"}},
	}
	if asked := fake.askedOf(); len(asked) != 1 || !reflect.DeepEqual(asked[0], want) {
		t.Errorf("the decision was asked %+v", asked)
	}
	if names := fake.names(); !slices.Equal(names, []string{"triage", "a"}) {
		t.Errorf("launched %v: a decision runs no terminal agent", names)
	}
	if runs, _ := fake.runner.Runs(project); len(runs) != 2 {
		t.Errorf("the agents' own log holds %+v", runs)
	}
	if event := fake.launched[1].event; event.Subject != "automation p, step a, after pick, each ended" || !slices.Equal(event.Handoffs, []agent.Handoff{{Step: "triage", Note: "Only a is needed."}}) {
		t.Errorf("a was started by %+v", event)
	}
	fake.end(t, "a", 0)
	if event := fake.launched[2].event; event.Subject != "automation p, step join, after a, each ended" {
		t.Errorf("join was started by %+v", event)
	}
	fake.end(t, "join", 0)
	run := latestOf(t, runner, project)
	wantOutcomes := map[string]agent.Outcome{"triage": agent.Ended, "pick": agent.Ended, "a": agent.Ended, "b": NotChosen, "c": NotChosen, "join": agent.Ended, "tail": NotChosen}
	if outcomes := outcomesOf(run); run.Outcome != agent.Ended || !mapsEqual(outcomes, wantOutcomes) {
		t.Errorf("the run is %s with %v", run.Outcome, outcomes)
	}
	if pick := run.Steps[1]; !slices.Equal(pick.Chose, []string{"a"}) || pick.Session != "" || pick.EndedAt == nil || !reflect.DeepEqual(pick.Handed, map[string][]agent.Handoff{"a": {{Step: "triage", Note: "Only a is needed."}}}) {
		t.Errorf("pick is logged as %+v", pick)
	}
}

func TestADecisionMayChooseSeveralOrNoneAndAStepItWasNotAskedOfIsPassedOver(t *testing.T) {
	runner, fake, project := deciding(t)
	fake.decides("pick", "c", "join", "a")
	run := settledAs(t, runner, project, map[string]agent.Outcome{"triage": agent.Ended, "pick": agent.Ended, "a": agent.Running, "b": NotChosen, "c": agent.Running, "join": Pending, "tail": Pending})
	if chose := run.Steps[1].Chose; !slices.Equal(chose, []string{"a", "c"}) {
		t.Errorf("pick is logged as choosing %v", chose)
	}

	runner, fake, project = deciding(t)
	fake.decides("pick")
	run = settledAs(t, runner, project, map[string]agent.Outcome{"triage": agent.Ended, "pick": agent.Ended, "a": NotChosen, "b": NotChosen, "c": NotChosen, "join": NotChosen, "tail": NotChosen})
	if run.Outcome != agent.Ended {
		t.Errorf("the run is %s", run.Outcome)
	}
}

func TestADecisionThatCannotBeAnsweredFailsAndSkipsTheStepsAfterIt(t *testing.T) {
	runner, fake, project := deciding(t)
	fake.cannotDecide("pick", errors.New("The decision model could not be reached."))
	run := settledAs(t, runner, project, map[string]agent.Outcome{"triage": agent.Ended, "pick": agent.Failed, "a": Skipped, "b": Skipped, "c": Skipped, "join": Skipped, "tail": Skipped})
	if pick := run.Steps[1]; run.Outcome != agent.Failed || pick.Error != "The decision model could not be reached." || pick.Chose != nil {
		t.Errorf("the run is %s with pick logged as %+v", run.Outcome, pick)
	}
}

func TestAStepChosenIsSkippedWhenAnotherStepBeforeItFailsAndADecisionWithNothingAfterItEndsUnasked(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Automation{Name: "p", Nodes: []Node{
		decision("pick"),
		step("broken"),
		step("both", "pick", "broken"),
		decision("last", "pick"),
	}})
	fake.decides("pick", "both", "last")
	runner.Run("p", project, "p", agent.ManualEvent, nil)
	settledAs(t, runner, project, map[string]agent.Outcome{"pick": agent.Ended, "broken": agent.Running, "both": Pending, "last": agent.Ended})
	fake.end(t, "broken", 1)
	run := settledAs(t, runner, project, map[string]agent.Outcome{"pick": agent.Ended, "broken": agent.Failed, "both": Skipped, "last": agent.Ended})
	if run.Outcome != agent.Failed {
		t.Errorf("the run is %s", run.Outcome)
	}
	if asked := fake.askedOf(); len(asked) != 1 || asked[0].Step != "pick" || len(asked[0].Handoffs) != 0 {
		t.Errorf("the decision model was asked %+v", asked)
	}
}

func TestAStepAfterTwoDecisionsIsHandedEachNoteOnceAndADecisionHandsOnWhatADecisionBeforeItWasHanded(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Automation{Name: "p", Nodes: []Node{
		step("triage"),
		decision("outer", "triage"),
		decision("inner", "outer"),
		step("last", "outer", "inner"),
	}})
	fake.decides("outer", "inner", "last")
	fake.decides("inner", "last")
	runner.Run("p", project, "p", agent.ManualEvent, nil)
	if err := fake.handOff(t, "triage", agent.HandingOff{Note: "Three tickets."}); err != nil {
		t.Fatal(err)
	}
	settledAs(t, runner, project, map[string]agent.Outcome{"triage": agent.Ended, "outer": agent.Ended, "inner": agent.Ended, "last": agent.Running})
	handed := []agent.Handoff{{Step: "triage", Note: "Three tickets."}}
	fake.mutex.Lock()
	event := fake.launched[1].event
	fake.mutex.Unlock()
	if event.Subject != "automation p, step last, after outer, inner, each ended" || !slices.Equal(event.Handoffs, handed) {
		t.Errorf("last was started by %+v", event)
	}
	if asked := fake.askedOf()[1]; asked.Step != "inner" || !slices.Equal(asked.Handoffs, handed) {
		t.Errorf("inner was asked %+v", asked)
	}
}

func TestADecisionHandsEachStepItChoseOnlyWhatItSplitOffForItAndAStepAfterTwoOfThemBothParts(t *testing.T) {
	runner, fake, project := newRunner(t)
	write(t, project, Automation{Name: "p", Nodes: []Node{
		step("triage"),
		decision("pick", "triage"),
		step("a", "pick"),
		step("b", "pick"),
		decision("inner", "pick"),
		step("c", "inner"),
		step("both", "pick", "inner"),
	}})
	bug, typo := agent.Handoff{Step: "triage", Note: "1. A bug."}, agent.Handoff{Step: "triage", Note: "2. A typo."}
	fake.decidesHanding("pick", map[string][]agent.Handoff{"a": {bug}, "b": {typo}, "inner": {typo}, "both": {bug}})
	fake.decidesHanding("inner", map[string][]agent.Handoff{"c": {typo}, "both": {typo}})
	runner.Run("p", project, "p", agent.ManualEvent, nil)
	if err := fake.handOff(t, "triage", agent.HandingOff{Note: "1. A bug.\n\n2. A typo."}); err != nil {
		t.Fatal(err)
	}
	run := settledAs(t, runner, project, map[string]agent.Outcome{"triage": agent.Ended, "pick": agent.Ended, "a": agent.Running, "b": agent.Running, "inner": agent.Ended, "c": agent.Running, "both": agent.Running})
	want := map[string][]agent.Handoff{"a": {bug}, "b": {typo}, "c": {typo}, "both": {bug, typo}}
	fake.mutex.Lock()
	for _, one := range fake.launched[1:] {
		if !slices.Equal(one.event.Handoffs, want[one.name]) {
			t.Errorf("%s was handed %+v", one.name, one.event.Handoffs)
		}
	}
	fake.mutex.Unlock()
	if asked := fake.askedOf(); len(asked) != 2 || asked[1].Step != "inner" || !slices.Equal(asked[1].Handoffs, []agent.Handoff{typo}) {
		t.Errorf("the decisions were asked %+v", asked)
	}
	if handed := run.Steps[1].Handed; !slices.Equal(handed["b"], []agent.Handoff{typo}) || len(handed) != 4 {
		t.Errorf("pick is logged as handing %+v", handed)
	}
}

func TestStoppingARunWhileADecisionIsAskedFailsItAndSkipsTheStepsAfterIt(t *testing.T) {
	runner, _, project := deciding(t)
	if err := runner.Stop(project, "p"); err != nil {
		t.Fatal(err)
	}
	run := settledAs(t, runner, project, map[string]agent.Outcome{"triage": agent.Ended, "pick": agent.Failed, "a": Skipped, "b": Skipped, "c": Skipped, "join": Skipped, "tail": Skipped})
	if said := run.Steps[1].Error; said != "It was stopped before the decision model answered." {
		t.Errorf("the stopped decision says %q", said)
	}
}

func TestARunStillHeldStartedWhenAFreshReadOfItsFileSaysSoWithNoMonotonicReading(t *testing.T) {
	runner, _, project := newRunner(t)
	write(t, project, Automation{Name: "ship", Nodes: []Node{{Name: "by hand", Trigger: &Trigger{Kind: agent.ManualKind}}, step("build", "by hand")}})
	if _, err := runner.Run("p", project, "ship", agent.ManualEvent, nil); err != nil {
		t.Fatal(err)
	}
	if held := latestOf(t, runner, project).StartedAt; held != held.Round(0) {
		t.Errorf("held %v", held)
	}
}
