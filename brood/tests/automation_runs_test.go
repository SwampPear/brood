package tests

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/automations"
)

// A chain of two steps after a trigger run by hand, the first run by the agent one and the second by two.
const chainNodes = "  go: {trigger: manual}\n  first: {after: [go], agent: one}\n  second: {after: [first], agent: two}\n"

// Writes agents of a project that claude runs, each of which says what it was told and then where brood's tools are, in files named for it, so the first is whole once the second is there, then stays until its run is ended.
func writeAgentsThatStay(t *testing.T, project string, names ...string) {
	t.Helper()
	for _, name := range names {
		script := fmt.Sprintf("printf '%%s\\n' \"$BROOD_TASK\" > %[1]s.told\necho \"$BROOD_MCP_URL\" > %[1]s.url\nsleep 30\n", name)
		writeProjectFile(t, project, "agents/"+name+".md", "---\nterminalAgent: claude\n---\n"+script)
	}
}

// Waits until an agent that stays is running in the project, hands off this note as it, and returns what the agent was told.
func handOffAs(t *testing.T, project, agent, note string) string {
	t.Helper()
	tools := writtenByRun(t, project, agent+".url")
	told := writtenByRun(t, project, agent+".told")
	toolSays(t, tools, "hand_off", map[string]any{"note": note})
	for _, file := range []string{agent + ".url", agent + ".told"} {
		if err := os.Remove(filepath.Join(project, file)); err != nil {
			t.Fatal(err)
		}
	}
	return told
}

// Asks brood to run a project's automation by hand, and returns the status code, the run it answered with and why it refused.
func runAutomation(t *testing.T, api, project, name string) (int, automations.Run, string) {
	t.Helper()
	code, answer := send(t, http.MethodPost, api+"/api/automations/run", jsonOf(t, map[string]string{"project": project, "name": name}))
	var run automations.Run
	var refusal struct{ Error string }
	if err := json.Unmarshal([]byte(answer), &run); err != nil || json.Unmarshal([]byte(answer), &refusal) != nil {
		t.Fatalf("running %s answered %d %s", name, code, answer)
	}
	return code, run, refusal.Error
}

// Runs a project's automation by hand, which must work.
func startAutomation(t *testing.T, api, project, name string) automations.Run {
	t.Helper()
	code, run, refusal := runAutomation(t, api, project, name)
	if code != http.StatusOK || run.Outcome != agents.OutcomeRunning || !strings.HasPrefix(run.ID, "automation-") {
		t.Fatalf("running %s answered %d %+v %s, want a run that is running", name, code, run, refusal)
	}
	return run
}

// Returns the runs of a project's automation, newest first.
func runsOf(t *testing.T, api, project, name string) []automations.Run {
	t.Helper()
	code, found := readAutomations(t, api, project)
	if code != http.StatusOK {
		t.Fatalf("the automations answered %d", code)
	}
	runs := []automations.Run{}
	for _, run := range found.Runs {
		if run.Automation == name {
			runs = append(runs, run)
		}
	}
	return runs
}

// Waits until the newest run of a project's automation is over, which it must be this way, and returns it.
func wantAutomationOver(t *testing.T, api, project, name string, want agents.Outcome) automations.Run {
	t.Helper()
	deadline := time.Now().Add(patience)
	for {
		runs := runsOf(t, api, project, name)
		if len(runs) > 0 && runs[0].Outcome == want && runs[0].EndedAt != nil {
			return runs[0]
		}
		if len(runs) > 0 && runs[0].Outcome != agents.OutcomeRunning || time.Now().After(deadline) {
			said, _ := json.Marshal(runs)
			t.Fatalf("the runs of %s are %s, want the newest %s", name, said, want)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Waits until a project's automation has a run, and returns the newest.
func wantAutomationStarted(t *testing.T, api, project, name string) automations.Run {
	t.Helper()
	deadline := time.Now().Add(patience)
	for {
		if runs := runsOf(t, api, project, name); len(runs) > 0 {
			return runs[0]
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s never ran", name)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// Returns how each step of a run stands, as words.
func stepsOf(run automations.Run) string {
	outcomes, _ := standings(run.Steps, nil)
	return outcomes
}

// Starts a host for the decision model and puts an API's decision model on it. The host answers each question with the choice chosen for what it was asked about, of which it is sure.
func decideWith(t *testing.T, api string, choose func(part string) string) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var asked struct{ State struct{ Part string } }
		_ = json.Unmarshal(body, &asked)
		choice := choose(asked.State.Part)
		answer, _ := json.Marshal(map[string]any{"answers": map[string]any{"for": map[string]any{"type": "choice", "choice": choice, "probabilities": map[string]float64{choice: 0.9}}}})
		_, _ = w.Write(answer)
	}))
	t.Cleanup(server.Close)
	change := fmt.Sprintf(`{"decision":{"host":"custom","model":"jev"},"keys":{"custom":"sk-test"},"customBaseUrl":"%s/api/v1/"}`, server.URL)
	if code, said := send(t, http.MethodPut, api+"/api/models/settings", change); code != http.StatusOK {
		t.Fatalf("setting the models answered %d %s", code, said)
	}
}

// Checks the steps of an automation run one after another, each in a run of its agent that is told what started it and what the step before handed off, and that the run is logged as it moves on, which the pages hear.
func TestStepsRunOneAfterAnotherEachToldWhatTheOneBeforeHandedOff(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	writeAgentsThatStay(t, handbook, "one", "two")
	writeAutomation(t, handbook, "p", chainNodes)
	if run := startAutomation(t, api, handbook, "p"); stepsOf(run) != "ended, pending, pending" || run.StartedBy != nil {
		t.Fatalf("the run starts as %+v, want its trigger ended and its steps waiting", run)
	}

	told := handOffAs(t, handbook, "one", "from first\n\nand more")
	if !strings.HasSuffix(told, "## What started this run\n\np, step first, after go") {
		t.Fatalf("one was told %q, want what started it and nothing handed off", told)
	}
	told = handOffAs(t, handbook, "two", "all done")
	if want := "## What started this run\n\np, step second, after first\n\n### What first handed off\n\nfrom first\n\nand more"; !strings.HasSuffix(told, want) {
		t.Fatalf("two was told %q, want it to end with %q", told, want)
	}

	run := wantAutomationOver(t, api, handbook, "p", agents.OutcomeEnded)
	first, second := run.Steps[1], run.Steps[2]
	if stepsOf(run) != "ended, ended, ended" || first.Session == nil || first.Note == nil || *first.Note != "from first\n\nand more" || second.Note == nil || *second.Note != "all done" || second.EndedAt == nil {
		t.Fatalf("the run is logged as %+v, want each step ended with its session and its note", run)
	}
	_, found := readAgents(t, api, handbook)
	if len(found.Runs) != 2 || found.Runs[1].Session != *first.Session || found.Runs[1].StartedBy == nil || *found.Runs[1].StartedBy != "p, step first, after go" {
		t.Fatalf("the agents' runs are %+v, want the run of each step with what started it", found.Runs)
	}
}

// Checks a page hears that the automations changed as a run starts and as it ends.
func TestAPageHearsARunStartAndEnd(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	writeAutomation(t, handbook, "p", "  go: {trigger: manual}\n")
	time.Sleep(600 * time.Millisecond)
	heard := listenForEvents(t, api)
	startAutomation(t, api, handbook, "p")
	wantEvents(t, heard, "automations")
	if run := wantAutomationOver(t, api, handbook, "p", agents.OutcomeEnded); stepsOf(run) != "ended" {
		t.Fatalf("the run is %+v, want its trigger ended", run)
	}
}

// Checks a step whose agent fails skips those after it and fails the run, saying why.
func TestAStepThatFailsSkipsThoseAfterItAndFailsTheRun(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	writeAgentsThatStay(t, handbook, "two")
	writeProjectFile(t, handbook, "agents/one.md", "---\nterminalAgent: claude\n---\nexit 3\n")
	writeAutomation(t, handbook, "p", chainNodes)
	startAutomation(t, api, handbook, "p")
	run := wantAutomationOver(t, api, handbook, "p", agents.OutcomeFailed)
	if failed := run.Steps[1]; stepsOf(run) != "ended, failed, skipped" || failed.Error == nil || !strings.Contains(*failed.Error, "status 3") {
		t.Fatalf("the run is %+v, want its first step failed with status 3 and its second skipped", run)
	}
}

// Checks two steps that run one agent at once clash: the second cannot start, which fails it, and the first goes on.
func TestTwoStepsThatRunOneAgentAtOnceClash(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	writeAgentsThatStay(t, handbook, "one")
	writeAutomation(t, handbook, "p", "  a: {trigger: manual}\n  b: {trigger: manual}\n  first: {after: [a], agent: one}\n  second: {after: [b], agent: one}\n")
	startAutomation(t, api, handbook, "p")
	handOffAs(t, handbook, "one", "done")
	run := wantAutomationOver(t, api, handbook, "p", agents.OutcomeFailed)
	if clashed := run.Steps[3]; stepsOf(run) != "ended, ended, ended, failed" || clashed.Error == nil || !strings.Contains(*clashed.Error, "already running") || clashed.Session != nil {
		t.Fatalf("the run is %+v, want its second step failed as already running", run)
	}
}

// Checks stopping a run ends the shell of the step that is going and skips the rest, and that a run which is not going is not found to stop.
func TestStoppingARunEndsTheShellOfTheStepGoingAndSkipsTheRest(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	writeAgentsThatStay(t, handbook, "one", "two")
	writeAutomation(t, handbook, "p", chainNodes)
	startAutomation(t, api, handbook, "p")
	writtenByRun(t, handbook, "one.url")
	stop := api + "/api/automations/run?project=" + strings.ReplaceAll(handbook, "/", "%2F") + "&name=p"
	if code, answer := send(t, http.MethodDelete, stop, ""); code != http.StatusNoContent {
		t.Fatalf("stopping answered %d %s, want 204", code, answer)
	}
	run := wantAutomationOver(t, api, handbook, "p", agents.OutcomeEnded)
	if stepsOf(run) != "ended, ended, skipped" || len(listTerminals(t, api)) != 0 {
		t.Fatalf("the run is %+v with the shells %+v, want its second step skipped and no shell left", run, listTerminals(t, api))
	}
	if code, _ := send(t, http.MethodDelete, stop, ""); code != http.StatusNotFound {
		t.Fatalf("stopping a run that is over answered %d, want 404", code)
	}
}

// Checks an automation that cannot run is refused with its problem and not logged, that one brood does not know is not found, and that one runs once at a time.
func TestAnAutomationThatCannotRunIsRefusedAndNotLogged(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	writeAgentsThatStay(t, handbook, "one")
	writeAutomation(t, handbook, "broken", "  go: {trigger: manual}\n  first: {after: [go], agent: nobody}\n")
	writeAutomation(t, handbook, "p", "  go: {trigger: manual}\n  first: {after: [go], agent: one}\n")
	if code, _, refusal := runAutomation(t, api, handbook, "broken"); code != http.StatusBadRequest || !strings.Contains(refusal, "no agent of that name") {
		t.Fatalf("running one that cannot run answered %d %s, want 400 with its problem", code, refusal)
	}
	if code, _, _ := runAutomation(t, api, handbook, "ghost"); code != http.StatusNotFound {
		t.Fatalf("running an unknown automation answered %d, want 404", code)
	}
	if code, _, _ := runAutomation(t, api, t.TempDir(), "p"); code != http.StatusNotFound {
		t.Fatalf("running in an unknown project answered %d, want 404", code)
	}
	startAutomation(t, api, handbook, "p")
	if code, _, refusal := runAutomation(t, api, handbook, "p"); code != http.StatusConflict || !strings.Contains(refusal, "already running") {
		t.Fatalf("running it twice answered %d %s, want 409", code, refusal)
	}
	if _, found := readAutomations(t, api, handbook); len(found.Runs) != 1 {
		t.Fatalf("the runs are %+v, want the one that started alone", found.Runs)
	}
	handOffAs(t, handbook, "one", "done")
	wantAutomationOver(t, api, handbook, "p", agents.OutcomeEnded)
}

// Checks the last fifty runs of each automation are kept, so a busy one does not push out another's.
func TestTheLastFiftyRunsOfEachAutomationAreKept(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	writeAutomation(t, handbook, "quiet", "  go: {trigger: manual}\n")
	writeAutomation(t, handbook, "busy", "  go: {trigger: manual}\n")
	startAutomation(t, api, handbook, "quiet")
	wantAutomationOver(t, api, handbook, "quiet", agents.OutcomeEnded)
	first := ""
	for i := range 52 {
		run := startAutomation(t, api, handbook, "busy")
		wantAutomationOver(t, api, handbook, "busy", agents.OutcomeEnded)
		if i == 0 {
			first = run.ID
		}
	}
	busy := runsOf(t, api, handbook, "busy")
	if len(busy) != 50 || busy[49].ID == first || len(runsOf(t, api, handbook, "quiet")) != 1 {
		t.Fatalf("%d runs of the busy one are kept, want the newest 50 and the quiet one's still", len(busy))
	}
}

// Checks a run is logged where its project went, and not at all once the project is deleted.
func TestAnAutomationsRunIsLoggedWhereItsProjectWentAndNotOnceThatIsDeleted(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	writeAgentsThatStay(t, handbook, "one")
	writeAutomation(t, handbook, "p", "  go: {trigger: manual}\n  first: {after: [go], agent: one}\n")
	startAutomation(t, api, handbook, "p")
	writtenByRun(t, handbook, "one.url")
	renamed := filepath.Join(filepath.Dir(handbook), "renamed")
	if code, _ := sendProjects(t, http.MethodPut, api+"/api/projects/rename", jsonOf(t, map[string]string{"folder": handbook, "name": "renamed"})); code != http.StatusOK {
		t.Fatalf("renaming answered %d, want 200", code)
	}
	handOffAs(t, renamed, "one", "moved")
	wantAutomationOver(t, api, renamed, "p", agents.OutcomeEnded)
	startAutomation(t, api, renamed, "p")
	writtenByRun(t, renamed, "one.url")
	if code, _ := sendProjects(t, http.MethodDelete, api+"/api/projects", jsonOf(t, map[string]string{"folder": renamed})); code != http.StatusOK {
		t.Fatalf("deleting answered %d, want 200", code)
	}
	time.Sleep(600 * time.Millisecond)
	if _, err := os.Stat(renamed); !os.IsNotExist(err) {
		t.Fatalf("the deleted project's folder is back (%v), want its run not logged", err)
	}
}

// Checks a run goes on to the step its decision chose, handed its share of what the decision was handed, and that a step it did not choose is not chosen, which fails nothing.
func TestARunGoesOnToTheStepItsDecisionChoseAndLogsWhatThatWasHanded(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	decideWith(t, api, func(part string) string {
		if strings.Contains(part, "typo") {
			return "1. quick"
		}
		return "no step"
	})
	writeAgentsThatStay(t, handbook, "one", "two", "three")
	writeProjectFile(t, handbook, "agents/router.md", agentThatDecides)
	writeAutomation(t, handbook, "p", "  go: {trigger: manual}\n  triage: {after: [go], agent: one}\n  route: {after: [triage], agent: router}\n  quick: {after: [route], agent: two}\n  plan: {after: [route], agent: three}\n")
	startAutomation(t, api, handbook, "p")
	handOffAs(t, handbook, "one", "a typo in the readme\n\nthe weather")
	told := handOffAs(t, handbook, "two", "fixed")
	if want := "p, step quick, after route\n\n### What triage handed off\n\na typo in the readme"; !strings.HasSuffix(told, want) {
		t.Fatalf("two was told %q, want it to end with %q", told, want)
	}
	run := wantAutomationOver(t, api, handbook, "p", agents.OutcomeEnded)
	chose := run.Steps[2].Chose
	if stepsOf(run) != "ended, ended, ended, ended, not chosen" || len(chose) != 1 || chose[0].Step != "quick" || len(chose[0].Handed) != 1 || chose[0].Handed[0] != (agents.Handoff{Step: "triage", Note: "a typo in the readme"}) {
		t.Fatalf("the run is %+v, want quick alone chosen and handed the typo", run)
	}
}

// Checks a decision that cannot be asked fails its step and skips those after it.
func TestADecisionThatCannotBeAskedFailsAndSkipsThoseAfterIt(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	writeAgentsThatStay(t, handbook, "two")
	writeProjectFile(t, handbook, "agents/router.md", agentThatDecides)
	writeAutomation(t, handbook, "p", "  go: {trigger: manual}\n  route: {after: [go], agent: router}\n  quick: {after: [route], agent: two}\n")
	startAutomation(t, api, handbook, "p")
	run := wantAutomationOver(t, api, handbook, "p", agents.OutcomeFailed)
	if stepsOf(run) != "ended, failed, skipped" || run.Steps[1].Error == nil || run.Steps[1].Chose != nil {
		t.Fatalf("the run is %+v, want its decision failed with why and the step after it skipped", run)
	}
}

// Checks a step runs an automation from its input, handed what the step was, and hands on what reaches that automation's output, and that stopping the run stops the automation its step runs, which fails the step since its output was not reached.
func TestAStepRunsAnAutomationFromItsInputAndIsHandedBackWhatReachesItsOutput(t *testing.T) {
	api, handbook := startAPIForRuns(t, agents.Limits{})
	writeAgentsThatStay(t, handbook, "one", "two", "three")
	writeAutomation(t, handbook, "p", "  go: {trigger: manual}\n  first: {after: [go], agent: one}\n  nest: {after: [first], automation: ops/inner}\n  last: {after: [nest], agent: three}\n")
	writeAutomation(t, handbook, "ops/inner", innerNodes)
	startAutomation(t, api, handbook, "p")
	handOffAs(t, handbook, "one", "for the inner one")
	told := handOffAs(t, handbook, "two", "from the inner one")
	if want := "ops/inner, step work, after in\n\n### What in handed off\n\nfor the inner one"; !strings.HasSuffix(told, want) {
		t.Fatalf("two was told %q, want it to end with %q", told, want)
	}
	told = handOffAs(t, handbook, "three", "done")
	if want := "p, step last, after nest\n\n### What nest handed off\n\nfrom the inner one"; !strings.HasSuffix(told, want) {
		t.Fatalf("three was told %q, want it to end with %q", told, want)
	}
	outer, inner := wantAutomationOver(t, api, handbook, "p", agents.OutcomeEnded), wantAutomationOver(t, api, handbook, "ops/inner", agents.OutcomeEnded)
	if stepsOf(outer) != "ended, ended, ended, ended" || stepsOf(inner) != "skipped, ended, ended, ended" || inner.StartedBy == nil || *inner.StartedBy != "p, step nest, after first" {
		t.Fatalf("the runs are %+v and %+v, want the inner one run from its input by the step", outer, inner)
	}

	startAutomation(t, api, handbook, "p")
	handOffAs(t, handbook, "one", "again")
	writtenByRun(t, handbook, "two.url")
	if code, _ := send(t, http.MethodDelete, api+"/api/automations/run", jsonOf(t, map[string]string{"project": handbook, "name": "p"})); code != http.StatusNoContent {
		t.Fatalf("stopping answered %d, want 204", code)
	}
	outer, inner = wantAutomationOver(t, api, handbook, "p", agents.OutcomeFailed), wantAutomationOver(t, api, handbook, "ops/inner", agents.OutcomeEnded)
	if stepsOf(outer) != "ended, ended, failed, skipped" || stepsOf(inner) != "skipped, ended, ended, skipped" || !strings.Contains(*outer.Steps[2].Error, "without reaching its output") || len(listTerminals(t, api)) != 0 {
		t.Fatalf("the stopped runs are %+v and %+v, want the inner one stopped short of its output, which fails the step that ran it", outer, inner)
	}
}
