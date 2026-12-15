package automation_test

import (
	. "github.com/SwampPear/brood/backend/internal/automation"

	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SwampPear/brood/backend/internal/agent"
)

const scenarioAutomation = "p"

type stepScript struct {
	exitCode      int
	handOff       *agent.HandingOff
	question      string
	answer        string
	failsToLaunch bool
	stopsTheRun   bool
	// chose is what a decision is answered with, in place of every step after it.
	chose []string
	// cannotDecide is a decision the decision model does not answer.
	cannotDecide bool
}

type scenario struct {
	name        string
	nodes       []Node
	fired       []string
	scripts     map[string]stepScript
	wantSteps   map[string]agent.Outcome
	wantRun     agent.Outcome
	earlierRuns int
}

func exitsWith(code int) stepScript {
	return stepScript{exitCode: code}
}

func handsOff(note string) stepScript {
	return stepScript{handOff: &agent.HandingOff{Note: note}}
}

func chooses(next ...string) stepScript {
	return stepScript{chose: append([]string{}, next...)}
}

func cannotDecide() stepScript {
	return stepScript{cannotDecide: true}
}

func asksThenHandsOff(question, answer, note string) stepScript {
	return stepScript{question: question, answer: answer, handOff: &agent.HandingOff{Note: note}}
}

func manualTrigger(name string) Node {
	return Node{Name: name, Trigger: &Trigger{Kind: agent.ManualKind}}
}

func everyTrigger(name, every string) Node {
	return Node{Name: name, Trigger: &Trigger{Kind: EveryKind, Config: every}}
}

func outcomesAs(outcome agent.Outcome, names ...string) map[string]agent.Outcome {
	outcomes := map[string]agent.Outcome{}
	for _, name := range names {
		outcomes[name] = outcome
	}
	return outcomes
}

func allEnded(nodes []Node) map[string]agent.Outcome {
	outcomes := map[string]agent.Outcome{}
	for _, node := range nodes {
		outcomes[node.Name] = agent.Ended
	}
	return outcomes
}

func chainOf(length int) []Node {
	linkName := func(index int) string { return fmt.Sprintf("link %02d", index) }
	nodes := []Node{step(linkName(0))}
	for index := 1; index < length; index++ {
		nodes = append(nodes, step(linkName(index), linkName(index-1)))
	}
	return nodes
}

func fanOutOf(width int) []Node {
	nodes := []Node{step("start"), decision("split", "start")}
	wide := []string{}
	for index := range width {
		name := fmt.Sprintf("wide %02d", index)
		nodes, wide = append(nodes, step(name, "split")), append(wide, name)
	}
	return append(nodes, step("join", wide...))
}

// decisionChainOf is a step, then a chain of decisions each going on to the next, then a last step, so what the first step handed off passes through every one of them.
func decisionChainOf(length int) []Node {
	linkName := func(index int) string { return fmt.Sprintf("decision %02d", index) }
	nodes := []Node{step("start"), decision(linkName(0), "start")}
	for index := 1; index < length; index++ {
		nodes = append(nodes, decision(linkName(index), linkName(index-1)))
	}
	return append(nodes, step("last", linkName(length-1)))
}

func diamond() []Node {
	return []Node{manualTrigger("go"), decision("split", "go"), step("left", "split"), step("right", "split"), step("join", "left", "right")}
}

func choosingLayout() []Node {
	return []Node{step("triage"), decision("pick", "triage"), step("a", "pick"), step("b", "pick"), step("c", "pick"), step("join", "a", "b"), step("tail", "c")}
}

func scenarios() []scenario {
	chain := []Node{manualTrigger("go"), step("a", "go"), step("b", "a"), step("c", "b")}
	twoTriggers := []Node{everyTrigger("hourly", "1h"), manualTrigger("by hand"), step("on the hour", "hourly"), step("when asked", "by hand")}
	fullNote := strings.Repeat("n", agent.NoteLimit)
	return []scenario{
		{
			name:      "chain of 3",
			nodes:     chain,
			scripts:   map[string]stepScript{"a": handsOff("a found three tickets"), "b": handsOff("b fixed them")},
			wantSteps: allEnded(chain),
			wantRun:   agent.Ended,
		},
		{
			name:      "diamond",
			nodes:     diamond(),
			scripts:   map[string]stepScript{"left": handsOff("left is done")},
			wantSteps: allEnded(diamond()),
			wantRun:   agent.Ended,
		},
		{
			name:      "50 wide into one join",
			nodes:     fanOutOf(50),
			wantSteps: allEnded(fanOutOf(50)),
			wantRun:   agent.Ended,
		},
		{
			name:      "50 deep",
			nodes:     chainOf(50),
			wantSteps: allEnded(chainOf(50)),
			wantRun:   agent.Ended,
		},
		{
			name:  "two triggers with one fired",
			nodes: twoTriggers,
			fired: []string{"by hand"},
			wantSteps: map[string]agent.Outcome{
				"hourly": Skipped, "on the hour": Skipped, "by hand": agent.Ended, "when asked": agent.Ended,
			},
			wantRun: agent.Ended,
		},
		{
			name: "exit 1 mid-branch beside an independent branch",
			nodes: []Node{
				step("start"),
				decision("split", "start"),
				step("broken", "split"),
				step("after broken", "broken"),
				step("apart", "split"),
				step("after apart", "apart"),
				step("join", "after broken", "after apart"),
			},
			scripts: map[string]stepScript{"broken": exitsWith(1)},
			wantSteps: map[string]agent.Outcome{
				"start": agent.Ended, "split": agent.Ended, "broken": agent.Failed, "after broken": Skipped,
				"apart": agent.Ended, "after apart": agent.Ended, "join": Skipped,
			},
			wantRun: agent.Failed,
		},
		{
			name:    "a step that fails to launch",
			nodes:   []Node{step("first"), decision("split", "first"), step("cannot launch", "split"), step("after it", "cannot launch"), step("fine", "split")},
			scripts: map[string]stepScript{"cannot launch": {failsToLaunch: true}},
			wantSteps: map[string]agent.Outcome{
				"first": agent.Ended, "split": agent.Ended, "cannot launch": agent.Failed, "after it": Skipped, "fine": agent.Ended,
			},
			wantRun: agent.Failed,
		},
		{
			name:    "stopped mid-run",
			nodes:   []Node{step("first"), decision("split", "first"), step("going", "split"), step("beside", "split"), step("waiting", "going")},
			scripts: map[string]stepScript{"going": {stopsTheRun: true}},
			wantSteps: map[string]agent.Outcome{
				"first": agent.Ended, "split": agent.Ended, "going": agent.Ended, "beside": agent.Ended, "waiting": Skipped,
			},
			wantRun: agent.Ended,
		},
		{
			name:    "a decision picks one of three",
			nodes:   choosingLayout(),
			scripts: map[string]stepScript{"triage": handsOff("Only a is needed."), "pick": chooses("a"), "a": handsOff("a is done")},
			wantSteps: map[string]agent.Outcome{
				"triage": agent.Ended, "pick": agent.Ended, "a": agent.Ended, "b": NotChosen, "c": NotChosen, "join": agent.Ended, "tail": NotChosen,
			},
			wantRun: agent.Ended,
		},
		{
			name:      "a decision picks none",
			nodes:     choosingLayout(),
			scripts:   map[string]stepScript{"triage": handsOff("Nothing to do."), "pick": chooses()},
			wantSteps: map[string]agent.Outcome{"triage": agent.Ended, "pick": agent.Ended, "a": NotChosen, "b": NotChosen, "c": NotChosen, "join": NotChosen, "tail": NotChosen},
			wantRun:   agent.Ended,
		},
		{
			name: "nested decisions",
			nodes: []Node{
				step("triage"),
				decision("outer", "triage"),
				decision("inner", "outer"),
				step("x", "outer"),
				step("y", "inner"),
				step("z", "inner"),
				step("join", "x", "z"),
				step("tail", "y"),
			},
			scripts: map[string]stepScript{"triage": handsOff("Go inside, only z."), "outer": chooses("inner"), "inner": chooses("z")},
			wantSteps: map[string]agent.Outcome{
				"triage": agent.Ended, "outer": agent.Ended, "inner": agent.Ended, "x": NotChosen, "y": NotChosen, "z": agent.Ended, "join": agent.Ended, "tail": NotChosen,
			},
			wantRun: agent.Ended,
		},
		{
			name:    "a decision the model does not answer, beside a branch apart",
			nodes:   append(choosingLayout(), step("apart")),
			scripts: map[string]stepScript{"triage": handsOff("Something to route."), "pick": cannotDecide()},
			wantSteps: map[string]agent.Outcome{
				"triage": agent.Ended, "pick": agent.Failed, "a": Skipped, "b": Skipped, "c": Skipped, "join": Skipped, "tail": Skipped, "apart": agent.Ended,
			},
			wantRun: agent.Failed,
		},
		{
			name: "a decision after a join hands on what both branches handed it",
			nodes: []Node{
				manualTrigger("go"), decision("split", "go"), step("left", "split"), step("right", "split"),
				decision("pick", "left", "right"), step("a", "pick"), step("b", "pick"),
			},
			scripts: map[string]stepScript{"left": handsOff("left found a bug"), "right": handsOff("right found a typo"), "pick": chooses("b")},
			wantSteps: map[string]agent.Outcome{
				"go": agent.Ended, "split": agent.Ended, "left": agent.Ended, "right": agent.Ended, "pick": agent.Ended, "a": NotChosen, "b": agent.Ended,
			},
			wantRun: agent.Ended,
		},
		{
			name:    "a branch a decision chose fails beside one that ends",
			nodes:   choosingLayout(),
			scripts: map[string]stepScript{"triage": handsOff("a and c."), "pick": chooses("a", "c"), "a": exitsWith(1)},
			wantSteps: map[string]agent.Outcome{
				"triage": agent.Ended, "pick": agent.Ended, "a": agent.Failed, "b": NotChosen, "c": agent.Ended, "join": Skipped, "tail": agent.Ended,
			},
			wantRun: agent.Failed,
		},
		{
			name:    "stopped before a decision is asked",
			nodes:   []Node{step("first"), decision("split", "first"), step("going", "split"), decision("pick", "going"), step("a", "pick"), step("b", "pick")},
			scripts: map[string]stepScript{"going": {stopsTheRun: true}},
			wantSteps: map[string]agent.Outcome{
				"first": agent.Ended, "split": agent.Ended, "going": agent.Ended, "pick": Skipped, "a": Skipped, "b": Skipped,
			},
			wantRun: agent.Ended,
		},
		{
			name:      "30 decisions deep",
			nodes:     decisionChainOf(30),
			scripts:   map[string]stepScript{"start": handsOff("carried through every decision")},
			wantSteps: allEnded(decisionChainOf(30)),
			wantRun:   agent.Ended,
		},
		{
			name:      "a step asks the person, is answered, then hands off",
			nodes:     []Node{step("first"), step("asker", "first"), step("last", "asker")},
			scripts:   map[string]stepScript{"asker": asksThenHandsOff("Drop the old table?", "Yes, drop it.", "Dropped the old table.")},
			wantSteps: outcomesAs(agent.Ended, "first", "asker", "last"),
			wantRun:   agent.Ended,
		},
		{
			name:        "a diamond beside 200 ended runs with full notes",
			nodes:       diamond(),
			scripts:     map[string]stepScript{"left": handsOff(fullNote), "right": handsOff(fullNote), "join": handsOff(fullNote)},
			wantSteps:   allEnded(diamond()),
			wantRun:     agent.Ended,
			earlierRuns: 200,
		},
	}
}

type stage struct {
	scene    scenario
	project  string
	runner   *Runner
	fake     *fakeShells
	launches chan launched
	changed  chan struct{}
}

func prepare(tb testing.TB, scene scenario) stage {
	tb.Helper()
	project := tb.TempDir()
	fake := &fakeShells{}
	for node, script := range scene.scripts {
		if script.failsToLaunch {
			fake.failFor = node
		}
	}
	launches := make(chan launched, 2*len(scene.nodes))
	changed := make(chan struct{}, 1)
	launchAndTell := func(project, session string, chosen agent.Agent, event agent.Event) error {
		if err := fake.launch(project, session, chosen, event); err != nil {
			return err
		}
		launches <- launched{name: chosen.Name, session: session, event: event}
		return nil
	}
	fake.runner = agent.NewRunner(agent.Hooks{Launch: launchAndTell, Finish: fake.finish}, time.Hour, time.Hour)
	tellChanged := func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
	runner := NewRunner(fake.runner, fake.decide, tellChanged, func(err error) { tb.Error(err) }, nil)
	for _, node := range scene.nodes {
		switch {
		case isDecision(node) && scene.scripts[node.Name].cannotDecide:
			fake.cannotDecide(node.Name, errors.New("The decision model could not be reached."))
		case isDecision(node):
			fake.decides(node.Name, chosenIn(scene, node)...)
		}
		if node.Agent == "" {
			continue
		}
		if _, err := agent.Write(project, agentOf(node)); err != nil {
			tb.Fatal(err)
		}
	}
	if _, err := Write(project, Automation{Name: scenarioAutomation, Nodes: scene.nodes}); err != nil {
		tb.Fatal(err)
	}
	writeEarlierRuns(tb, project, scene)
	return stage{scene: scene, project: project, runner: runner, fake: fake, launches: launches, changed: changed}
}

// chosenIn is what a scenario's decision is answered with: what its script says, or else every step after it.
func chosenIn(scene scenario, decision Node) []string {
	chose := []string{}
	if script, scripted := scene.scripts[decision.Name]; scripted {
		return append(chose, script.chose...)
	}
	for _, node := range scene.nodes {
		if slices.Contains(node.After, decision.Name) {
			chose = append(chose, node.Name)
		}
	}
	return chose
}

func writeEarlierRuns(tb testing.TB, project string, scene scenario) {
	tb.Helper()
	if scene.earlierRuns == 0 {
		return
	}
	runs := []Run{}
	for index := range scene.earlierRuns {
		started := time.Now().Add(-time.Duration(index+1) * time.Hour)
		ended := started.Add(time.Minute)
		run := Run{Automation: scenarioAutomation, ID: fmt.Sprintf("automation-earlier-%d", index), Event: agent.ManualEvent, StartedAt: started, EndedAt: &ended, Outcome: agent.Ended}
		for _, node := range scene.nodes {
			step := StepRun{Node: node.Name, StartedAt: &started, EndedAt: &ended, Outcome: agent.Ended}
			if node.Agent != "" {
				step.Session, step.Note = fmt.Sprintf("agent-earlier-%d-%s", index, node.Name), strings.Repeat("n", agent.NoteLimit)
			}
			run.Steps = append(run.Steps, step)
		}
		runs = append(runs, run)
	}
	body, err := json.Marshal(runs)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(automationRunsFile(project)), 0o755)
	}
	if err == nil {
		err = os.WriteFile(automationRunsFile(project), body, 0o644)
	}
	if err != nil {
		tb.Fatal(err)
	}
}

func automationRunsFile(project string) string {
	return filepath.Join(project, ".brood", "automations", "runs.json")
}

func runOf(tb testing.TB, stage stage, id string) Run {
	tb.Helper()
	runs, err := stage.runner.Runs(stage.project)
	if err != nil {
		tb.Fatal(err)
	}
	index := slices.IndexFunc(runs, func(run Run) bool { return run.ID == id })
	if index < 0 {
		tb.Fatalf("run %s is not in the log", id)
	}
	return runs[index]
}

func stepOf(run Run, node string) StepRun {
	index := slices.IndexFunc(run.Steps, func(step StepRun) bool { return step.Node == node })
	if index < 0 {
		return StepRun{}
	}
	return run.Steps[index]
}

const scenarioDeadline = 10 * time.Second

func playToItsEnd(tb testing.TB, stage stage) Run {
	tb.Helper()
	started, err := stage.runner.Run(scenarioAutomation, stage.project, scenarioAutomation, agent.ManualEvent, stage.scene.fired)
	if err != nil {
		tb.Fatal(err)
	}
	deadline := time.After(scenarioDeadline)
	for {
		if run := runOf(tb, stage, started.ID); run.Outcome != agent.Running {
			return run
		}
		select {
		case one := <-stage.launches:
			playScript(tb, stage, started.ID, one)
		case <-stage.changed:
		case <-deadline:
			tb.Fatalf("the run never ended: %v", outcomesOf(runOf(tb, stage, started.ID)))
		}
	}
}

func playScript(tb testing.TB, stage stage, runID string, one launched) {
	tb.Helper()
	script, agents := stage.scene.scripts[one.name], stage.fake.runner
	switch {
	case script.stopsTheRun:
		if err := stage.runner.Stop(stage.project, scenarioAutomation); err != nil {
			tb.Fatal(err)
		}
	case script.question != "":
		if err := agents.Ask(one.session, script.question); err != nil {
			tb.Fatal(err)
		}
		waitUntilTheStepHasItsSession(tb, stage, runID, one.name)
		tellTheTerminalAgent := func(string) error { return nil }
		if err := stage.runner.Answer(stage.project, scenarioAutomation, one.name, script.question, script.answer, tellTheTerminalAgent); err != nil {
			tb.Fatal(err)
		}
		if err := agents.HandOff(one.session, *script.handOff); err != nil {
			tb.Fatal(err)
		}
	case script.handOff != nil:
		if err := agents.HandOff(one.session, *script.handOff); err != nil {
			tb.Fatal(err)
		}
	default:
		agents.Exited(one.session, script.exitCode)
		agents.Ended(one.session)
	}
}

// waitUntilTheStepHasItsSession waits for a step launched on another goroutine to have its session logged, which an answer to it is addressed by.
func waitUntilTheStepHasItsSession(tb testing.TB, stage stage, runID, node string) {
	tb.Helper()
	deadline := time.After(scenarioDeadline)
	for stepOf(runOf(tb, stage, runID), node).Session == "" {
		select {
		case <-stage.changed:
		case <-deadline:
			tb.Fatalf("%s never had its session logged", node)
		}
	}
}

func checkOutcomes(tb testing.TB, scene scenario, run Run) {
	tb.Helper()
	if outcomes := outcomesOf(run); run.Outcome != scene.wantRun || !mapsEqual(outcomes, scene.wantSteps) {
		tb.Errorf("the run is %s with %v, wanted %s with %v", run.Outcome, outcomes, scene.wantRun, scene.wantSteps)
	}
	for node, script := range scene.scripts {
		if step := stepOf(run, node); script.question != "" && (step.Question != script.question || step.Answer != script.answer) {
			tb.Errorf("%s logged the question %q answered %q", node, step.Question, step.Answer)
		}
	}
}

func checkInvariants(tb testing.TB, stage stage, run Run) {
	tb.Helper()
	if run.Outcome == agent.Running {
		tb.Errorf("the run is still running")
	}
	nodes := map[string]Node{}
	for _, node := range stage.scene.nodes {
		nodes[node.Name] = node
	}
	continues := func(before, next string) bool {
		step := stepOf(run, before)
		return step.Outcome == agent.Ended && (!isDecision(nodes[before]) || slices.Contains(step.Chose, next))
	}
	var handedBy func(before, next string) []agent.Handoff
	handedBy = func(before, next string) []agent.Handoff {
		handed := []agent.Handoff{}
		if !continues(before, next) {
			return handed
		}
		if isDecision(nodes[before]) {
			for _, earlier := range nodes[before].After {
				handed = append(handed, handedBy(earlier, before)...)
			}
			return handed
		}
		if note := stepOf(run, before).Note; note != "" {
			handed = append(handed, agent.Handoff{Step: before, Note: note})
		}
		return handed
	}
	for _, step := range run.Steps {
		if step.Outcome == Pending || step.Outcome == agent.Running {
			tb.Errorf("%s is left %s", step.Node, step.Outcome)
		}
		node := nodes[step.Node]
		if isDecision(node) {
			checkADecision(tb, stage, run, node, step)
		}
		if node.Kind() != AgentNode || isDecision(node) || step.StartedAt == nil {
			continue
		}
		startedBy := len(node.After) == 0
		for _, before := range node.After {
			startedBy = startedBy || continues(before, step.Node)
			if outcome := stepOf(run, before).Outcome; outcome == agent.Failed || outcome == agent.TimedOut || outcome == Skipped {
				tb.Errorf("%s started after %s, which is %s", step.Node, before, outcome)
			}
		}
		if !startedBy {
			tb.Errorf("%s started though nothing before it let it continue", step.Node)
		}
	}
	stage.fake.mutex.Lock()
	launchedSteps := slices.Clone(stage.fake.launched)
	stage.fake.mutex.Unlock()
	launchCounts := map[string]int{}
	for _, one := range launchedSteps {
		if launchCounts[one.name]++; launchCounts[one.name] > 1 {
			tb.Errorf("%s was launched %d times", one.name, launchCounts[one.name])
		}
		wantHandoffs := []agent.Handoff{}
		for _, before := range nodes[one.name].After {
			wantHandoffs = append(wantHandoffs, handedBy(before, one.name)...)
		}
		if !slices.Equal(one.event.Handoffs, wantHandoffs) {
			tb.Errorf("%s was handed %+v, wanted %+v", one.name, one.event.Handoffs, wantHandoffs)
		}
	}
	checkTheLogMatchesTheDisk(tb, stage, run)
}

// checkADecision checks a decision ran no terminal agent, chose only what it was answered with from among the steps after it, and left each step it did not choose, and that nothing else started, not chosen.
func checkADecision(tb testing.TB, stage stage, run Run, decision Node, step StepRun) {
	tb.Helper()
	if step.Session != "" || step.Note != "" {
		tb.Errorf("the decision %s is logged with the session %q and the note %q", decision.Name, step.Session, step.Note)
	}
	if step.Outcome != agent.Ended {
		if len(step.Chose) != 0 {
			tb.Errorf("the decision %s is %s yet chose %v", decision.Name, step.Outcome, step.Chose)
		}
		return
	}
	followers := []Node{}
	for _, node := range stage.scene.nodes {
		if slices.Contains(node.After, decision.Name) {
			followers = append(followers, node)
		}
	}
	answered := chosenIn(stage.scene, decision)
	for _, follower := range followers {
		chosen := slices.Contains(step.Chose, follower.Name)
		if chosen != slices.Contains(answered, follower.Name) {
			tb.Errorf("the decision %s was answered %v and is logged as choosing %v", decision.Name, answered, step.Chose)
		}
		startedByAnother := slices.ContainsFunc(follower.After, func(before string) bool {
			earlier := stepOf(run, before)
			return before != decision.Name && earlier.Outcome == agent.Ended && (len(earlier.Chose) == 0 || slices.Contains(earlier.Chose, follower.Name))
		})
		if outcome := stepOf(run, follower.Name).Outcome; !chosen && !startedByAnother && outcome != NotChosen && outcome != Skipped {
			tb.Errorf("%s was not chosen by %s and is %s", follower.Name, decision.Name, outcome)
		}
	}
	if len(step.Chose) > len(followers) {
		tb.Errorf("the decision %s chose %v among %d steps", decision.Name, step.Chose, len(followers))
	}
}

func checkTheLogMatchesTheDisk(tb testing.TB, stage stage, run Run) {
	tb.Helper()
	body, err := os.ReadFile(automationRunsFile(stage.project))
	if err != nil {
		tb.Fatal(err)
	}
	onDisk := []Run{}
	if err := json.Unmarshal(body, &onDisk); err != nil {
		tb.Fatal(err)
	}
	index := slices.IndexFunc(onDisk, func(logged Run) bool { return logged.ID == run.ID })
	if index < 0 {
		tb.Fatalf("run %s is not in runs.json", run.ID)
	}
	read, _ := json.Marshal(run)
	logged, _ := json.Marshal(onDisk[index])
	if !bytes.Equal(read, logged) {
		tb.Errorf("the run read back is %s but runs.json holds %s", read, logged)
	}
}

func TestScenarios(t *testing.T) {
	for _, scene := range scenarios() {
		t.Run(scene.name, func(t *testing.T) {
			stage := prepare(t, scene)
			run := playToItsEnd(t, stage)
			checkOutcomes(t, scene, run)
			checkInvariants(t, stage, run)
		})
	}
}

func BenchmarkScenarios(b *testing.B) {
	for _, scene := range scenarios() {
		b.Run(scene.name, func(b *testing.B) {
			for range b.N {
				b.StopTimer()
				stage := prepare(b, scene)
				b.StartTimer()
				run := playToItsEnd(b, stage)
				b.StopTimer()
				checkOutcomes(b, scene, run)
				os.RemoveAll(stage.project)
				b.StartTimer()
			}
		})
	}
}

func BenchmarkCheckingTheClockAcross200ActiveAutomations(b *testing.B) {
	runner, fake, project, at := newClockedRunner(b)
	names := []string{}
	for index := range 200 {
		names = append(names, fmt.Sprintf("hourly %03d", index))
		write(b, project, hourly(names[index], true))
	}
	watch := watchOf(b, runner, project)
	CheckClock(watch, at.now())
	for _, name := range names {
		fake.end(b, name, 0)
	}
	at.pass(time.Minute)
	b.ResetTimer()
	for range b.N {
		CheckClock(watch, at.now())
	}
	b.StopTimer()
	if launched := len(fake.names()); launched != 200 {
		b.Errorf("launched %d runs: a check started automations not due", launched)
	}
}
