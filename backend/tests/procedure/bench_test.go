package procedure_test

import (
	. "github.com/SwampPear/brood/backend/internal/procedure"

	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SwampPear/brood/backend/internal/automation"
)

const scenarioProcedure = "p"

type stepScript struct {
	exitCode      int
	handOff       *automation.HandingOff
	question      string
	answer        string
	failsToLaunch bool
	stopsTheRun   bool
}

type scenario struct {
	name        string
	nodes       []Node
	fired       []string
	scripts     map[string]stepScript
	wantSteps   map[string]automation.Outcome
	wantRun     automation.Outcome
	earlierRuns int
}

func exitsWith(code int) stepScript {
	return stepScript{exitCode: code}
}

func handsOff(note string) stepScript {
	return stepScript{handOff: &automation.HandingOff{Note: note}}
}

func chooses(note string, next ...string) stepScript {
	return stepScript{handOff: &automation.HandingOff{Note: note, Next: append([]string{}, next...)}}
}

func asksThenHandsOff(question, answer, note string) stepScript {
	return stepScript{question: question, answer: answer, handOff: &automation.HandingOff{Note: note}}
}

func manualTrigger(name string) Node {
	return Node{Name: name, Trigger: &Trigger{Kind: automation.ManualKind}}
}

func everyTrigger(name, every string) Node {
	return Node{Name: name, Trigger: &Trigger{Kind: EveryKind, Config: every}}
}

func outcomesAs(outcome automation.Outcome, names ...string) map[string]automation.Outcome {
	outcomes := map[string]automation.Outcome{}
	for _, name := range names {
		outcomes[name] = outcome
	}
	return outcomes
}

func allEnded(nodes []Node) map[string]automation.Outcome {
	outcomes := map[string]automation.Outcome{}
	for _, node := range nodes {
		outcomes[node.Name] = automation.Ended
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
	nodes := []Node{step("start")}
	wide := []string{}
	for index := range width {
		name := fmt.Sprintf("wide %02d", index)
		nodes, wide = append(nodes, step(name, "start")), append(wide, name)
	}
	return append(nodes, step("join", wide...))
}

func diamond() []Node {
	return []Node{manualTrigger("go"), step("left", "go"), step("right", "go"), step("join", "left", "right")}
}

func choosingLayout() []Node {
	return []Node{chooser("pick"), step("a", "pick"), step("b", "pick"), step("c", "pick"), step("join", "a", "b"), step("tail", "c")}
}

func scenarios() []scenario {
	chain := []Node{manualTrigger("go"), step("a", "go"), step("b", "a"), step("c", "b")}
	twoTriggers := []Node{everyTrigger("hourly", "1h"), manualTrigger("by hand"), step("on the hour", "hourly"), step("when asked", "by hand")}
	fullNote := strings.Repeat("n", automation.NoteLimit)
	return []scenario{
		{
			name:      "chain of 3",
			nodes:     chain,
			scripts:   map[string]stepScript{"a": handsOff("a found three tickets"), "b": handsOff("b fixed them")},
			wantSteps: allEnded(chain),
			wantRun:   automation.Ended,
		},
		{
			name:      "diamond",
			nodes:     diamond(),
			scripts:   map[string]stepScript{"left": handsOff("left is done")},
			wantSteps: allEnded(diamond()),
			wantRun:   automation.Ended,
		},
		{
			name:      "50 wide into one join",
			nodes:     fanOutOf(50),
			wantSteps: allEnded(fanOutOf(50)),
			wantRun:   automation.Ended,
		},
		{
			name:      "50 deep",
			nodes:     chainOf(50),
			wantSteps: allEnded(chainOf(50)),
			wantRun:   automation.Ended,
		},
		{
			name:  "two triggers with one fired",
			nodes: twoTriggers,
			fired: []string{"by hand"},
			wantSteps: map[string]automation.Outcome{
				"hourly": Skipped, "on the hour": Skipped, "by hand": automation.Ended, "when asked": automation.Ended,
			},
			wantRun: automation.Ended,
		},
		{
			name: "exit 1 mid-branch beside an independent branch",
			nodes: []Node{
				step("start"),
				step("broken", "start"),
				step("after broken", "broken"),
				step("apart", "start"),
				step("after apart", "apart"),
				step("join", "after broken", "after apart"),
			},
			scripts: map[string]stepScript{"broken": exitsWith(1)},
			wantSteps: map[string]automation.Outcome{
				"start": automation.Ended, "broken": automation.Failed, "after broken": Skipped,
				"apart": automation.Ended, "after apart": automation.Ended, "join": Skipped,
			},
			wantRun: automation.Failed,
		},
		{
			name:    "a step that fails to launch",
			nodes:   []Node{step("first"), step("cannot launch", "first"), step("after it", "cannot launch"), step("fine", "first")},
			scripts: map[string]stepScript{"cannot launch": {failsToLaunch: true}},
			wantSteps: map[string]automation.Outcome{
				"first": automation.Ended, "cannot launch": automation.Failed, "after it": Skipped, "fine": automation.Ended,
			},
			wantRun: automation.Failed,
		},
		{
			name:    "stopped mid-run",
			nodes:   []Node{step("first"), step("going", "first"), step("beside", "first"), step("waiting", "going")},
			scripts: map[string]stepScript{"going": {stopsTheRun: true}},
			wantSteps: map[string]automation.Outcome{
				"first": automation.Ended, "going": automation.Ended, "beside": automation.Ended, "waiting": Skipped,
			},
			wantRun: automation.Ended,
		},
		{
			name:    "a chooser picks one of three",
			nodes:   choosingLayout(),
			scripts: map[string]stepScript{"pick": chooses("Only a is needed.", "a"), "a": handsOff("a is done")},
			wantSteps: map[string]automation.Outcome{
				"pick": automation.Ended, "a": automation.Ended, "b": NotChosen, "c": NotChosen, "join": automation.Ended, "tail": NotChosen,
			},
			wantRun: automation.Ended,
		},
		{
			name:      "a chooser picks none",
			nodes:     choosingLayout(),
			scripts:   map[string]stepScript{"pick": chooses("Nothing to do.")},
			wantSteps: map[string]automation.Outcome{"pick": automation.Ended, "a": NotChosen, "b": NotChosen, "c": NotChosen, "join": NotChosen, "tail": NotChosen},
			wantRun:   automation.Ended,
		},
		{
			name: "nested choosers",
			nodes: []Node{
				chooser("outer"),
				chooser("inner", "outer"),
				step("x", "outer"),
				step("y", "inner"),
				step("z", "inner"),
				step("join", "x", "z"),
				step("tail", "y"),
			},
			scripts: map[string]stepScript{"outer": chooses("Go inside.", "inner"), "inner": chooses("Only z.", "z")},
			wantSteps: map[string]automation.Outcome{
				"outer": automation.Ended, "inner": automation.Ended, "x": NotChosen, "y": NotChosen, "z": automation.Ended, "join": automation.Ended, "tail": NotChosen,
			},
			wantRun: automation.Ended,
		},
		{
			name:      "a step asks the person, is answered, then hands off",
			nodes:     []Node{step("first"), step("asker", "first"), step("last", "asker")},
			scripts:   map[string]stepScript{"asker": asksThenHandsOff("Drop the old table?", "Yes, drop it.", "Dropped the old table.")},
			wantSteps: outcomesAs(automation.Ended, "first", "asker", "last"),
			wantRun:   automation.Ended,
		},
		{
			name:        "a diamond beside 200 ended runs with full notes",
			nodes:       diamond(),
			scripts:     map[string]stepScript{"left": handsOff(fullNote), "right": handsOff(fullNote), "join": handsOff(fullNote)},
			wantSteps:   allEnded(diamond()),
			wantRun:     automation.Ended,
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
	launchAndTell := func(project, session string, chosen automation.Automation, event automation.Event) error {
		if err := fake.launch(project, session, chosen, event); err != nil {
			return err
		}
		launches <- launched{name: chosen.Name, session: session, event: event}
		return nil
	}
	fake.runner = automation.NewRunner(automation.Hooks{Launch: launchAndTell, Finish: fake.finish}, time.Hour, time.Hour)
	tellChanged := func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
	runner := NewRunner(fake.runner, tellChanged, func(err error) { tb.Error(err) }, nil)
	for _, node := range scene.nodes {
		if node.Automation == "" {
			continue
		}
		if _, err := automation.Write(project, automation.Automation{Name: node.Automation, TerminalAgent: "claude", Instructions: "do " + node.Automation}); err != nil {
			tb.Fatal(err)
		}
	}
	if _, err := Write(project, Procedure{Name: scenarioProcedure, Nodes: scene.nodes}); err != nil {
		tb.Fatal(err)
	}
	writeEarlierRuns(tb, project, scene)
	return stage{scene: scene, project: project, runner: runner, fake: fake, launches: launches, changed: changed}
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
		run := Run{Procedure: scenarioProcedure, ID: fmt.Sprintf("procedure-earlier-%d", index), Event: automation.ManualEvent, StartedAt: started, EndedAt: &ended, Outcome: automation.Ended}
		for _, node := range scene.nodes {
			step := StepRun{Node: node.Name, StartedAt: &started, EndedAt: &ended, Outcome: automation.Ended}
			if node.Automation != "" {
				step.Session, step.Note = fmt.Sprintf("automation-earlier-%d-%s", index, node.Name), strings.Repeat("n", automation.NoteLimit)
			}
			run.Steps = append(run.Steps, step)
		}
		runs = append(runs, run)
	}
	body, err := json.Marshal(runs)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(procedureRunsFile(project)), 0o755)
	}
	if err == nil {
		err = os.WriteFile(procedureRunsFile(project), body, 0o644)
	}
	if err != nil {
		tb.Fatal(err)
	}
}

func procedureRunsFile(project string) string {
	return filepath.Join(project, ".brood", "procedures", "runs.json")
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
	started, err := stage.runner.Run(scenarioProcedure, stage.project, scenarioProcedure, automation.ManualEvent, stage.scene.fired)
	if err != nil {
		tb.Fatal(err)
	}
	deadline := time.After(scenarioDeadline)
	for {
		if run := runOf(tb, stage, started.ID); run.Outcome != automation.Running {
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
	script, automations := stage.scene.scripts[one.name], stage.fake.runner
	switch {
	case script.stopsTheRun:
		if err := stage.runner.Stop(stage.project, scenarioProcedure); err != nil {
			tb.Fatal(err)
		}
	case script.question != "":
		if err := automations.Ask(one.session, script.question); err != nil {
			tb.Fatal(err)
		}
		waitUntilTheStepHasItsSession(tb, stage, runID, one.name)
		tellTheTerminalAgent := func(string) error { return nil }
		if err := stage.runner.Answer(stage.project, scenarioProcedure, one.name, script.question, script.answer, tellTheTerminalAgent); err != nil {
			tb.Fatal(err)
		}
		if err := automations.HandOff(one.session, *script.handOff); err != nil {
			tb.Fatal(err)
		}
	case script.handOff != nil:
		if err := automations.HandOff(one.session, *script.handOff); err != nil {
			tb.Fatal(err)
		}
	default:
		automations.Exited(one.session, script.exitCode)
		automations.Ended(one.session)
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
	if run.Outcome == automation.Running {
		tb.Errorf("the run is still running")
	}
	nodes := map[string]Node{}
	for _, node := range stage.scene.nodes {
		nodes[node.Name] = node
	}
	continues := func(before, next string) bool {
		step := stepOf(run, before)
		return step.Outcome == automation.Ended && (!nodes[before].Choose || slices.Contains(step.Chose, next))
	}
	for _, step := range run.Steps {
		if step.Outcome == Pending || step.Outcome == automation.Running {
			tb.Errorf("%s is left %s", step.Node, step.Outcome)
		}
		node := nodes[step.Node]
		if node.Kind() != AutomationNode || step.StartedAt == nil {
			continue
		}
		startedBy := len(node.After) == 0
		for _, before := range node.After {
			startedBy = startedBy || continues(before, step.Node)
			if outcome := stepOf(run, before).Outcome; outcome == automation.Failed || outcome == automation.TimedOut || outcome == Skipped {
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
		wantHandoffs := []automation.Handoff{}
		for _, before := range nodes[one.name].After {
			if note := stepOf(run, before).Note; note != "" && continues(before, one.name) {
				wantHandoffs = append(wantHandoffs, automation.Handoff{Step: before, Note: note})
			}
		}
		if !slices.Equal(one.event.Handoffs, wantHandoffs) {
			tb.Errorf("%s was handed %+v, wanted %+v", one.name, one.event.Handoffs, wantHandoffs)
		}
	}
	checkTheLogMatchesTheDisk(tb, stage, run)
}

func checkTheLogMatchesTheDisk(tb testing.TB, stage stage, run Run) {
	tb.Helper()
	body, err := os.ReadFile(procedureRunsFile(stage.project))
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

func BenchmarkCheckingTheClockAcross200ActiveProcedures(b *testing.B) {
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
		b.Errorf("launched %d runs: a check started procedures not due", launched)
	}
}
